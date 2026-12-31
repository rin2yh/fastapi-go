"""Builds a FastAPI application from Go's description of it and serves it on an event loop
whose select() waits in the Go host. Handlers and dependencies are Go functions.

Frames: kind (1 byte), request id (u32 LE), JSON length (u32 LE), JSON, raw body.
Host -> guest: A application, R request, B body chunk, X client disconnected, V function result,
N a middleware calls next.
Guest -> host: U startup done, S response start, D response data, E response end, F failure,
C call of a Go function, N what next gave a middleware.
"""

import asyncio
import contextvars
import inspect
import itertools
import json
import keyword
import struct
import sys
import time
import traceback

from typing import Annotated, Any, ForwardRef, Literal

import _fastapigo
import fastapi
import fastapi.security
import fastapi.middleware.cors
import fastapi.middleware.gzip
import fastapi.middleware.httpsredirect
import fastapi.middleware.trustedhost
import pydantic
import pydantic_core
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


def _to_text(headers):
    return [[k.decode("latin-1"), v.decode("latin-1")] for k, v in headers]


def _to_bytes(headers):
    return [(k.lower().encode("latin-1"), v.encode("latin-1")) for k, v in headers]


class GoError(Exception):
    """An error a Go function returned."""

    def __init__(self, message, call):
        super().__init__(message)
        self.call = call


async def _call_go(fn, kwargs):
    call = next(_ids) & 0xFFFFFFFF
    meta, body = await _exchange(call, fn, pydantic_core.to_json(kwargs, by_alias=True))
    if (http := meta.get("http")) is not None:
        raise fastapi.HTTPException(http["status"], http.get("detail"), http.get("headers"))
    if (raw := _result(call, meta, body)) is not None:
        return raw
    return pydantic_core.from_json(body) if body else None


async def _exchange(call, fn, args=b""):
    _calls[call] = future = asyncio.get_running_loop().create_future()
    _emit(b"C", call, {"fn": fn, "rid": _rid.get(), "middleware": _middleware.get()}, args)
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
            self.models[name] = pydantic.create_model(name, __doc__=model.get("doc"), **fields)
        for model in self.models.values():
            model.model_rebuild(force=True, _types_namespace=self.models)

    def function(self, fn):
        """The Python callable of one Go function: the same object each time, so FastAPI caches it."""
        if fn in self.functions:
            return self.functions[fn]
        spec = self.spec["functions"][fn]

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
