"""Exception handlers written in Go. Every worker runs this before it builds the application,
so a change here takes effect without rebuilding the wasm."""

import fastapi
import fastapigo_guest as guest
from fastapi.encoders import jsonable_encoder
from fastapi.exception_handlers import http_exception_handler
from fastapi.exceptions import RequestValidationError
from starlette.exceptions import HTTPException


def _http(exc):
    return {"status": exc.status_code, "detail": exc.detail, "headers": exc.headers and dict(exc.headers)}


def _validation(exc):
    return {"errors": jsonable_encoder(exc.errors())}


def _go(exc):
    if not isinstance(exc.args[0], dict):
        raise exc  # no handler in Go takes it
    return {}


_KINDS = {"http": (HTTPException, _http), "validation": (RequestValidationError, _validation), "go": (guest.GoError, _go)}


def _handler(fn, describe):
    async def handler(request, exc):
        args = describe(exc)
        try:
            return await guest._call_go(fn, args)
        except fastapi.HTTPException as answer:
            return await http_exception_handler(request, answer)

    return handler


def _patch(build):
    def patched(self):
        app = build(self)
        for kind, fn in self.spec["errors"].items():
            cls, describe = _KINDS[kind]
            app.add_exception_handler(cls, _handler(fn, describe))
        return app

    return patched


guest._Builder.build = _patch(guest._Builder.build)
