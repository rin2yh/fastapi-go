"""Builds a FastAPI application from Go's description of it and serves it on an event loop
whose select() waits in the Go host. Handlers and dependencies are Go functions.

Frames: kind (1 byte), request id (u32 LE), JSON length (u32 LE), JSON, raw body.
Host -> guest: A application, R request, B body chunk, X client disconnected, V function result,
N a middleware calls next.
Guest -> host: U startup done, S response start, D response data, E response end, F failure,
C call of a Go function, N what next gave a middleware, K call of a Go validator, Q request over.

A C frame with "cleanup" runs what a dependency left for the end of the request: it names the call that made
it and, in "thrown", the exception that ended the request. Q follows the last of them: the host runs what no
frame asked for, and only then lets the request go.

pydantic validates synchronously, so a validator cannot await its result as C does: the host runs it inside
the send of K, and the next poll returns its V before any other frame.
"""

import asyncio
import contextvars
import inspect
import itertools
import json
import keyword
import math
import struct
import sys
import time
import traceback

from typing import Annotated, Any, ForwardRef, Literal

import _fastapigo
import fastapi
import fastapi.encoders
import fastapi.exception_handlers
import fastapi.exceptions
import fastapi.security
import fastapi.middleware.cors
import fastapi.middleware.gzip
import fastapi.middleware.httpsredirect
import fastapi.middleware.trustedhost
import pydantic
import pydantic_core
import starlette.exceptions
import starlette.middleware.errors

_HEAD = struct.Struct("<cII")


def _emit(kind, rid, meta=None, body=b""):
    head = json.dumps(meta).encode() if meta is not None else b""
    _fastapigo.send(b"".join((_HEAD.pack(kind, rid, len(head)), head, body)))


class _HostSelector:
    def __init__(self):
        self.closed = False

    def select(self, timeout=None):
        ms = -1 if timeout is None else max(0, int(timeout * 1000 + 0.999))
        if self.closed:
            time.sleep(0.01 if timeout is None else max(0, timeout))
            return []
        frames = []
        try:
            frame = _fastapigo.poll(ms)
            while frame is not None:
                frames.append(frame)
                frame = _fastapigo.poll(0)
        except EOFError:
            self.closed = True
            frames.append(None)
        return frames

    def close(self):
        pass


class HostLoop(asyncio.BaseEventLoop):
    def __init__(self, on_frame):
        super().__init__()
        self._selector = _HostSelector()
        self._on_frame = on_frame

    def _process_events(self, frames):
        for frame in frames:
            self._add_callback(asyncio.Handle(self._on_frame, (frame,), self))

    def _write_to_self(self):
        pass

    def run_in_executor(self, executor, func, *args):
        """WASI has no threads: the function runs inline."""
        future = self.create_future()
        try:
            future.set_result(func(*args))
        except Exception as exc:
            future.set_exception(exc)
        return future


def _patch_anyio():
    import anyio.to_thread

    async def run_sync(func, *args, abandon_on_cancel=False, cancellable=None, limiter=None):
        await asyncio.sleep(0)
        return contextvars.copy_context().run(func, *args)

    anyio.to_thread.run_sync = run_sync


class _Request:
    def __init__(self):
        self.queue = asyncio.Queue()
        self.finished = asyncio.Event()


class Server:
    def __init__(self, app):
        self.app = app
        self.requests = {}
        self.tasks = set()
        self.state = {}
        self.stop = None

    def on_frame(self, frame):
        if frame is None:
            self.stop.set()
            for future in _calls.values():
                future.cancel()  # a cleanup is shielded from the cancellation of its task
            return
        kind, rid, n = _HEAD.unpack_from(frame)
        meta = json.loads(frame[9 : 9 + n]) if n else None
        body = frame[9 + n :]
        if kind == b"R":
            self.requests[rid] = req = _Request()
            req.queue.put_nowait({"type": "http.request", "body": body, "more_body": meta["more"]})
            task = asyncio.get_running_loop().create_task(self.handle(rid, meta, req))
            self.tasks.add(task)
            task.add_done_callback(self.tasks.discard)
        elif kind == b"V":
            future = _calls.pop(rid, None)
            if future is not None and not future.done():
                future.set_result((meta, body))
        elif kind == b"N":
            if (call_next := _nexts.get(rid)) is not None:
                call_next()
        elif (req := self.requests.get(rid)) is not None:
            if kind == b"B":
                req.queue.put_nowait({"type": "http.request", "body": body, "more_body": meta["more"]})
            else:
                req.finished.set()
                req.queue.put_nowait({"type": "http.disconnect"})

    async def handle(self, rid, meta, req):
        _rid.set(rid)
        started = done = False
        body_read = False

        async def receive():
            nonlocal body_read
            if body_read and req.queue.empty():
                await req.finished.wait()
                return {"type": "http.disconnect"}
            message = await req.queue.get()
            if message["type"] == "http.request" and not message["more_body"]:
                body_read = True
            return message

        async def send(message):
            nonlocal started, done
            if message["type"] == "http.response.start":
                started = True
                _emit(b"S", rid, {"status": message["status"], "headers": _to_text(message.get("headers", ()))})
            elif message["type"] == "http.response.body":
                if body := message.get("body", b""):
                    _emit(b"D", rid, None, body)
                if not message.get("more_body", False) and not done:
                    done = True
                    _emit(b"E", rid)
                    req.finished.set()

        path = meta["path"]
        scope = {
            "type": "http",
            "asgi": {"version": "3.0", "spec_version": "2.3"},
            "http_version": meta["http_version"],
            "method": meta["method"],
            "scheme": meta["scheme"],
            "path": path,
            "raw_path": meta["raw_path"].encode("latin-1"),
            "query_string": meta["query"].encode("latin-1"),
            "root_path": "",
            "headers": [(k.encode("latin-1"), v.encode("latin-1")) for k, v in meta["headers"]],
            "client": meta["client"],
            "server": meta["server"],
            "state": self.state.copy(),
        }
        try:
            await self.app(scope, receive, send)
        except GoError:
            pass  # the host has the error and reports it
        except Exception:
            traceback.print_exc()
        finally:
            if not done:
                _emit(b"F", rid, {"started": started})
            if rid in _cleaning:
                _cleaning.discard(rid)
                _emit(b"Q", rid)
            self.requests.pop(rid, None)

    async def lifespan(self):
        inbox = asyncio.Queue()
        ready = asyncio.Event()
        ended = asyncio.Event()
        error = None

        async def send(message):
            nonlocal error
            kind = message["type"]
            if kind.endswith(".failed"):
                error = message.get("message", "") or kind
            (ready if "startup" in kind else ended).set()

        async def main():
            nonlocal error
            try:
                await self.app({"type": "lifespan", "asgi": {"version": "3.0"}, "state": self.state}, inbox.get, send)
            except Exception as exc:
                if inbox.empty() and not ready.is_set():
                    error = f"{type(exc).__name__}: {exc}"
            finally:
                ready.set()
                ended.set()

        task = asyncio.get_running_loop().create_task(main())
        inbox.put_nowait({"type": "lifespan.startup"})
        await ready.wait()

        async def shutdown():
            inbox.put_nowait({"type": "lifespan.shutdown"})
            await ended.wait()
            await task

        return error, shutdown

    async def main(self):
        self.stop = asyncio.Event()
        error, shutdown = await self.lifespan()
        _emit(b"U", 0, {"error": error})
        if error:
            return
        await self.stop.wait()
        for task in list(self.tasks):
            task.cancel()
        await asyncio.gather(*self.tasks, return_exceptions=True)
        await shutdown()



_rid = contextvars.ContextVar("rid")
_middleware = contextvars.ContextVar("middleware", default=0)  # the call id of the innermost one
_ids = itertools.count(1)
_calls = {}
_nexts = {}
_cleaning = set()  # the requests whose end the host waits for


def _to_text(headers):
    return [[k.decode("latin-1"), v.decode("latin-1")] for k, v in headers]


def _to_bytes(headers):
    return [(k.lower().encode("latin-1"), v.encode("latin-1")) for k, v in headers]


class GoError(Exception):
    """An error a Go function returned."""

    def __init__(self, message, call):
        super().__init__(message)
        self.call = call


async def _call_go(fn, kwargs, call=None):
    if call is None:
        call = next(_ids) & 0xFFFFFFFF
    meta, body = await _exchange(call, fn, pydantic_core.to_json(kwargs, by_alias=True))
    if (http := meta.get("http")) is not None:
        exc = fastapi.HTTPException(http["status"], http.get("detail"), http.get("headers"))
        exc.call = call
        raise exc
    if (raw := _result(call, meta, body)) is not None:
        return raw
    return pydantic_core.from_json(body) if body else None


async def _exchange(call, fn, args=b"", **more):
    _calls[call] = future = asyncio.get_running_loop().create_future()
    _emit(b"C", call, {"fn": fn, "rid": _rid.get(), "middleware": _middleware.get(), **more}, args)
    if _server.stop.is_set():
        future.cancel()  # the host answers no more
    try:
        return await future
    finally:
        _calls.pop(call, None)


def _result(call, meta, body):
    if (error := meta.get("error")) is not None:
        raise GoError(error, call)
    if (raw := meta.get("raw")) is not None:
        response = fastapi.Response(body, raw["status"])
        response.raw_headers.extend(_to_bytes(raw["headers"]))
        return response
    return None


def _dispatch(fn):
    """The function of @app.middleware("http") that runs one Go middleware."""

    async def dispatch(request, call_next):
        call = next(_ids) & 0xFFFFFFFF
        context = contextvars.copy_context()
        response = error = task = None

        async def run_next():
            nonlocal response, error
            _middleware.set(call)
            try:
                response = await call_next(request)
            except Exception as exc:
                error = exc
                go = isinstance(exc, GoError)
                message = str(exc) if go else f"{type(exc).__name__}: {exc}"
                _emit(b"N", _rid.get(), {"middleware": call, "error": message, "call": exc.call if go else 0})
            else:
                meta = {"status": response.status_code, "headers": _to_text(response.raw_headers)}
                _emit(b"N", _rid.get(), {"middleware": call, **meta})

        def start_next():
            nonlocal task
            task = asyncio.get_running_loop().create_task(run_next(), context=context)

        _nexts[call] = start_next
        try:
            meta, body = await _exchange(call, fn)
        finally:
            del _nexts[call]
            if task is not None:
                task.cancel()  # the middleware may answer without waiting for next
        if meta.get("reraise"):
            raise error
        if (kept := meta.get("keep")) is not None:
            response.status_code = kept["status"]
            response.raw_headers = _to_bytes(kept["headers"])
            return response
        return _result(call, meta, body)

    return dispatch


def _http(exc):
    return {"status": exc.status_code, "detail": exc.detail, "headers": exc.headers and dict(exc.headers)}


def _encodable(value):
    """The rejected input may hold what JSON cannot: NaN, lone surrogates, bytes that are not UTF-8."""
    if isinstance(value, dict):
        return {_encodable(k): _encodable(v) for k, v in value.items()}
    if isinstance(value, (list, tuple)):
        return [_encodable(v) for v in value]
    if isinstance(value, float) and not math.isfinite(value):
        return str(value)
    if isinstance(value, str):
        return value.encode("utf-8", "replace").decode()
    if isinstance(value, bytes):
        return value.decode("utf-8", "replace")
    return value


def _validation(exc):
    return {"errors": fastapi.encoders.jsonable_encoder(_encodable(exc.errors()))}


def _go(exc):
    if not isinstance(exc.args[0], dict):
        raise exc  # no handler in Go takes it
    return {}


# The exceptions Go functions answer, and what each passes to its function.
_EXCEPTIONS = {
    "http": (starlette.exceptions.HTTPException, _http),
    "validation": (fastapi.exceptions.RequestValidationError, _validation),
    "go": (GoError, _go),
}


def _thrown(exc):
    """What a cleanup in Go learns of the exception: the call whose error it is, when Go has the error."""
    if exc is None:
        return None
    call = getattr(exc, "call", 0)
    for kind in ("http", "validation"):
        cls, describe = _EXCEPTIONS[kind]
        if isinstance(exc, cls):
            return {"call": call, kind: _encodable(describe(exc))}
    return {"call": call, "error": _encodable(f"{type(exc).__name__}: {exc}")}


def _exception_handler(fn, describe):
    async def handler(request, exc):
        try:
            return await _call_go(fn, describe(exc))
        except fastapi.HTTPException as answer:
            return await fastapi.exception_handlers.http_exception_handler(request, answer)

    return handler


def _check_go(fn, value):
    """Runs a Go validator. Returns whether it left the value as it was, and the JSON of the new value."""
    _emit(b"K", 0, {"fn": fn}, pydantic_core.to_json(value, by_alias=True))
    frame = _fastapigo.poll(0)
    n = _HEAD.unpack_from(frame)[2]
    meta = json.loads(frame[9 : 9 + n])
    if (error := meta.get("error")) is not None:
        raise GoError(error, 0)
    if (errors := meta.get("errors")) is not None:
        lines = []
        for e in errors:
            line = {"loc": tuple(e["loc"]), "input": _at(value, e["loc"])}
            if kind := e.get("type"):
                line["type"] = pydantic_core.PydanticCustomError(kind, e["msg"])
            else:
                line["type"], line["ctx"] = "value_error", {"error": ValueError(e["msg"])}
            lines.append(line)
        raise pydantic_core.ValidationError.from_exception_data(fn, lines)
    return meta.get("same", False), frame[9 + n :]


def _at(value, loc):
    """The part of the value an error points at, or the whole value when the location leads nowhere."""
    part = value
    for key in loc:
        if isinstance(part, pydantic.BaseModel):
            names = {f.alias or name: name for name, f in type(part).model_fields.items()}
            if key not in names:
                return value
            part = getattr(part, names[key])
        else:
            try:
                part = part[key]
            except (KeyError, IndexError, TypeError):
                return value
    return part


_SCALARS = {
    "str": str, "int": int, "float": float, "bool": bool, "any": Any,
    "datetime": pydantic.AwareDatetime,
}
_PARAMS = {
    "path": fastapi.Path, "query": fastapi.Query, "header": fastapi.Header,
    "cookie": fastapi.Cookie, "body": fastapi.Body, "form": fastapi.Form,
}


class _Builder:
    def __init__(self, spec):
        self.spec = spec
        self.models = {}
        self.functions = {}

    def type(self, t):
        plain = self.plain(t)
        if not t.get("w"):
            return plain
        return Annotated[(plain, *(pydantic.AfterValidator(self.field_check(fn, t)) for fn in t["w"]))]

    def field_check(self, fn, t):
        adapter = None

        def check(value):
            nonlocal adapter
            same, body = _check_go(fn, value)
            if same:
                return value
            if adapter is None:
                adapter = pydantic.TypeAdapter(self.plain(t))
            return adapter.validate_json(body)

        return check

    def model_check(self, fn):
        def check(self):
            _check_go(fn, self)
            return self

        return pydantic.model_validator(mode="after")(check)

    def plain(self, t):
        kind = t["k"]
        if kind == "list":
            return list[self.type(t["e"])]
        if kind == "dict":
            return dict[str, self.type(t["e"])]
        if kind == "opt":
            return self.type(t["e"]) | None
        if kind == "enum":
            return Literal[tuple(t["v"])]
        if kind == "model":
            return self.models.get(t["n"]) or ForwardRef(t["n"])
        return _SCALARS[kind]

    def build_models(self):
        for name, model in self.spec["models"].items():
            fields = {}
            for f in model["fields"]:
                key, opts = f["name"], dict(f["opts"])
                plain = key.isidentifier() and not keyword.iskeyword(key) and key[0] != "_"
                if not plain or hasattr(pydantic.BaseModel, key):
                    opts["alias"] = key
                    key = f"field_{len(fields)}"
                fields[key] = (self.type(f["type"]), pydantic.Field(**opts))
            checks = {"go_validate": self.model_check(model["check"])} if model.get("check") else None
            self.models[name] = pydantic.create_model(
                name, __doc__=model.get("doc"), __validators__=checks, **fields
            )
        for model in self.models.values():
            model.model_rebuild(force=True, _types_namespace=self.models)

    def function(self, fn):
        """The Python callable of one Go function: the same object each time, so FastAPI caches it."""
        if fn in self.functions:
            return self.functions[fn]
        spec = self.spec["functions"][fn]

        if spec.get("cleanup"):

            async def handler(**kwargs):
                _cleaning.add(_rid.get())
                call = next(_ids) & 0xFFFFFFFF
                value = await _call_go(fn, kwargs, call)
                thrown = None
                try:
                    yield value
                except BaseException as exc:
                    thrown = exc
                    raise
                finally:
                    await _exchange(next(_ids) & 0xFFFFFFFF, fn, cleanup=call, thrown=_thrown(thrown))

        else:

            async def handler(**kwargs):
                return await _call_go(fn, kwargs)

        params = []
        for i, p in enumerate(spec["params"]):
            opts = dict(p["opts"])
            default = opts.pop("default", inspect.Parameter.empty)
            source = p["in"]
            if source == "depends":
                annotation = Annotated[Any, fastapi.Depends(self.function(p["fn"]))]
            elif source == "security":
                scheme = self.schemes[p["scheme"]]
                annotation = Annotated[Any, fastapi.Security(scheme, scopes=p.get("scopes") or [])]
            else:
                if source == "header":
                    opts["convert_underscores"] = False
                annotation = Annotated[self.type(p["type"]), _PARAMS[source](alias=p["name"], **opts)]
            params.append(
                inspect.Parameter(f"p{i}", inspect.Parameter.KEYWORD_ONLY, annotation=annotation, default=default)
            )
        handler.__signature__ = inspect.Signature(params)
        handler.__name__ = spec["name"]
        handler.__doc__ = spec.get("doc")
        self.functions[fn] = handler
        return handler

    def build(self):
        self.build_models()
        self.schemes = {
            name: getattr(fastapi.security, s["class"])(**s["args"]) for name, s in self.spec["schemes"].items()
        }
        app = fastapi.FastAPI(**self.spec["app"])
        for r in self.spec["routes"]:
            opts = dict(r["opts"])
            if r.get("response"):
                opts["response_model"] = self.type(r["response"])
            else:
                opts["response_model"] = None
            deps = [fastapi.Depends(self.function(d)) for d in r["dependencies"]]
            app.add_api_route(r["path"], self.function(r["fn"]), methods=[r["method"]], dependencies=deps, **opts)
        for m in self.spec["middleware"]:
            if m["name"] == "http":
                app.middleware("http")(_dispatch(m["fn"]))
                continue
            cls = {
                "cors": fastapi.middleware.cors.CORSMiddleware,
                "gzip": fastapi.middleware.gzip.GZipMiddleware,
                "trustedhost": fastapi.middleware.trustedhost.TrustedHostMiddleware,
                "httpsredirect": fastapi.middleware.httpsredirect.HTTPSRedirectMiddleware,
            }[m["name"]]
            app.add_middleware(cls, **m["args"])
        for kind, fn in self.spec["errors"].items():
            cls, describe = _EXCEPTIONS[kind]
            app.add_exception_handler(cls, _exception_handler(fn, describe))
        return app


_server = None


def build():
    """Reads the application's description, the host's first frame."""
    global _server
    try:
        frame = _fastapigo.poll(-1)
        _server = Server(_Builder(json.loads(frame[9:])).build())
        _emit(b"U", 0, {"error": None})
    except Exception as exc:
        _emit(b"U", 0, {"error": "".join(traceback.format_exception(exc))})


def serve():
    import random

    random.seed()
    loop = HostLoop(_server.on_frame)
    asyncio.set_event_loop(loop)
    try:
        loop.run_until_complete(_server.main())
    finally:
        sys.stdout.flush()
        sys.stderr.flush()


_patch_anyio()
