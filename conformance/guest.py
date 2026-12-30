"""Runs one official test file with pytest inside the translated interpreter, which has no threads.

Loaded by main.go, which defines JOB before it. The code under test is what build/build.sh baked in,
with the same shims as fastapigo_guest: only what the *tests* need of a second thread is replaced here.
TestClient runs the application on an event loop in another thread and blocks on concurrent futures.
Here the loop is created without a thread, and whoever would block on a future runs the loop instead.
"""

import asyncio
import concurrent.futures
import contextlib
import contextvars
import json
import os
import ssl
import sys
import threading
import time

import _fastapigo
import anyio.from_thread
import fastapigo_guest


class NeedsThread(BaseException):
    """Nothing in this interpreter can end the wait: only another thread could."""


def _report(**event):
    _fastapigo.send(json.dumps(event).encode())


class _Selector:
    def select(self, timeout=None):
        if timeout is None:
            raise NeedsThread("the event loop waits forever: only another thread could wake it")
        if timeout > 0:
            time.sleep(timeout)
        return []

    def close(self):
        pass


class Loop(fastapigo_guest.HostLoop):
    """The server's own event loop, whose waiting ends with its timers: no host sends frames here."""

    def __init__(self):
        super().__init__(None)
        self._selector = _Selector()


@contextlib.contextmanager
def _outside_loop():
    """Leaves the running event loop for a while, as code on another thread is outside it."""
    loop = asyncio._get_running_loop()
    if loop is None:
        yield
        return
    task = asyncio.tasks._swap_current_task(loop, None)
    asyncio._set_running_loop(None)
    try:
        yield
    finally:
        asyncio._set_running_loop(loop)
        asyncio.tasks._swap_current_task(loop, task)


_portals = []  # the event loops that would each have a thread


def _run_until(done):
    while not done():
        idle, wake = True, []
        for loop in list(_portals):
            if loop.is_running() or loop.is_closed():
                continue
            timers = [t._when for t in loop._scheduled if not t._cancelled]
            if loop._ready or (timers and min(timers) <= loop.time()):
                idle = False
                loop.call_soon(loop.stop)
                with _outside_loop():
                    loop.run_forever()
                if done():
                    return
            elif timers:
                wake.append(min(timers) - loop.time())
        if idle:
            if not wake:
                raise NeedsThread("a blocking wait that only another thread could end")
            time.sleep(max(0, min(wake)))


def _patch_futures():
    future = concurrent.futures.Future
    result, exception, wait = future.result, future.exception, concurrent.futures.wait

    def run_result(self, timeout=None):
        _run_until(self.done)
        return result(self, timeout)

    def run_exception(self, timeout=None):
        _run_until(self.done)
        return exception(self, timeout)

    def run_wait(fs, timeout=None, return_when=concurrent.futures.ALL_COMPLETED):
        fs = list(fs)
        _run_until(lambda: all(f.done() for f in fs))
        return wait(fs, timeout, return_when)

    def submit(self, fn, /, *args, **kwargs):
        f = future()
        try:
            f.set_result(fn(*args, **kwargs))
        except Exception as exc:
            f.set_exception(exc)
        return f

    future.result, future.exception = run_result, run_exception
    concurrent.futures.wait = concurrent.futures._base.wait = run_wait
    # OpenTelemetry's SDK detects its resources in a pool. No test uses one itself.
    concurrent.futures.ThreadPoolExecutor.submit = submit


@contextlib.contextmanager
def _start_blocking_portal(backend="asyncio", backend_options=None, *, name=None):
    """anyio.from_thread.start_blocking_portal, without its thread."""
    if backend != "asyncio":
        raise NeedsThread(f"the {backend} backend needs sockets")
    ready = concurrent.futures.Future()

    async def main():
        async with anyio.from_thread.BlockingPortal() as portal:
            portal._event_loop_thread_id = -1  # "another" thread's, so that this one may call it
            ready.set_result(portal)
            await portal.sleep_until_stopped()

    with _outside_loop():
        runner = asyncio.Runner(loop_factory=Loop, **(backend_options or {}))
        loop = runner.get_loop()
    _portals.append(loop)
    ended = concurrent.futures.Future()

    def finish(task):
        if not task.cancelled() and (exc := task.exception()) is not None:
            ended.set_exception(exc)
            if not ready.done():
                ready.set_exception(exc)
        else:
            ended.set_result(None)

    task = loop.create_task(main(), context=contextvars.Context())
    task.add_done_callback(finish)
    try:
        cancel = False
        portal = ready.result()
        try:
            yield portal
        except BaseException:
            cancel = True
            raise
        finally:
            with contextlib.suppress(RuntimeError):
                portal.call(portal.stop, cancel)
    finally:
        try:
            _run_until(ended.done)
        finally:
            _portals.remove(loop)
            with _outside_loop():
                runner.close()


class Plugin:
    """Reports each test to the host as it goes, so that a trap is put down to the test that caused it."""

    def __init__(self, job):
        self.skip = set(job["skip"])

    def pytest_addoption(self, parser):
        parser.addini("timeout", "pytest-timeout's: it needs signals or threads")

    def pytest_configure(self, config):
        config.addinivalue_line("markers", "xdist_group(name): pytest-xdist's")
        config.addinivalue_line("markers", "timeout(seconds): pytest-timeout's")

    def pytest_collection_modifyitems(self, items):
        items[:] = [i for i in items if i.nodeid not in self.skip]

    def pytest_collectreport(self, report):
        if report.outcome != "passed":
            _report(kind="collect", id=report.nodeid, outcome=report.outcome, text=self.text(report))

    def pytest_runtest_logstart(self, nodeid):
        _report(kind="start", id=nodeid)

    def pytest_runtest_logreport(self, report):
        outcome = report.outcome
        if hasattr(report, "wasxfail"):
            outcome = "xfailed"
        _report(
            kind="report", id=report.nodeid, when=report.when, outcome=outcome,
            text="" if outcome == "passed" else self.text(report),
        )

    @staticmethod
    def text(report):
        if isinstance(report.longrepr, tuple):
            return str(report.longrepr[2])
        return report.longreprtext


def main(job):
    os.environ.update(HOME="/tmp", TMPDIR="/tmp", PYTEST_DISABLE_PLUGIN_AUTOLOAD="1", TZ="UTC")
    # Names uvicorn and urllib3 read while they are imported; no test gets as far as TLS.
    for name, value in dict(
        OPENSSL_VERSION="OpenSSL 3.0.0", OPENSSL_VERSION_NUMBER=0x30000000, OPENSSL_VERSION_INFO=(3, 0, 0, 0, 0),
        CERT_NONE=0, CERT_OPTIONAL=1, CERT_REQUIRED=2, PROTOCOL_TLS=2, PROTOCOL_TLS_CLIENT=16, PROTOCOL_TLS_SERVER=17,
    ).items():
        setattr(ssl, name, value)
    os.getuid = lambda: 0  # pytest's tmp_path asks whose directory it is; WASI has no users
    os.chdir("/repo")
    sys.path += ["/site.zip", "/repo", "/repo/docs_src"]
    sys.argv = ["pytest"]
    _patch_futures()
    anyio.from_thread.start_blocking_portal = _start_blocking_portal
    type(asyncio.events._get_event_loop_policy())._loop_factory = Loop

    import pytest

    code = pytest.main(
        [
            "-q", "--capture=sys", "-p", "no:faulthandler", "-p", "no:cacheprovider", "-p", "no:terminalreporter",
            "-p", "anyio.pytest_plugin", "-p", "inline_snapshot.pytest_plugin", "-p", "pytest_codspeed.plugin",
            "--tb=short", job["file"],
        ],
        plugins=[Plugin(job)],
    )
    _report(kind="end", code=int(code))


main(json.loads(JOB))
