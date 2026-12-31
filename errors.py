"""Exception handlers written in Go. The process runs this once, while it makes the image its workers
start from, so a change here takes effect without rebuilding the wasm."""

import math

import fastapi
import fastapigo_guest as guest
from fastapi.encoders import jsonable_encoder
from fastapi.exception_handlers import http_exception_handler
from fastapi.exceptions import RequestValidationError
from starlette.exceptions import HTTPException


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
    return {"errors": jsonable_encoder(_encodable(exc.errors()))}


def _go(exc):
    if not isinstance(exc.args[0], dict):
        raise exc  # no handler in Go takes it
    return {}


_KINDS = {"http": (HTTPException, _http), "validation": (RequestValidationError, _validation), "go": (guest.GoError, _go)}


def _handler(fn, describe):
    async def handler(request, exc):
        try:
            return await guest._call_go(fn, describe(exc))
        except fastapi.HTTPException as answer:
            return await http_exception_handler(request, answer)

    return handler


_build = guest._Builder.build


def build(self):
    app = _build(self)
    for kind, fn in self.spec["errors"].items():
        cls, describe = _KINDS[kind]
        app.add_exception_handler(cls, _handler(fn, describe))
    return app


guest._Builder.build = build
