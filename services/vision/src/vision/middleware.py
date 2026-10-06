"""ASGI middlewares: request body limit, access logs and metrics."""

import logging
import time

from starlette.types import ASGIApp, Message, Receive, Scope, Send

from vision import metrics, problems

log = logging.getLogger("vision.http")
_QUIET = frozenset({"/healthz", "/readyz", "/metrics"})


class BodyLimit:
    """Rejects request bodies above a byte limit with 413, before full buffering."""

    def __init__(self, app: ASGIApp, max_bytes: int) -> None:
        """Wraps app with a body size limit."""
        self.app = app
        self.max_bytes = max_bytes

    async def __call__(self, scope: Scope, receive: Receive, send: Send) -> None:
        """Handles one ASGI call."""
        if scope["type"] != "http":
            await self.app(scope, receive, send)
            return
        reject = problems.response(413, "payload_too_large", "request body too large")
        length = dict(scope["headers"]).get(b"content-length", b"0")
        if length.isdigit() and int(length) > self.max_bytes:
            await reject(scope, receive, send)
            return
        received, started, rejected = 0, False, False

        async def limited_receive() -> Message:
            nonlocal received, rejected
            msg = await receive()
            received += len(msg.get("body", b""))
            if received > self.max_bytes:
                if not started and not rejected:
                    rejected = True
                    await reject(scope, receive, send)
                return {"type": "http.disconnect"}
            return msg

        async def guarded_send(msg: Message) -> None:
            nonlocal started
            if rejected:
                return
            started = started or msg["type"] == "http.response.start"
            await send(msg)

        await self.app(scope, limited_receive, guarded_send)


class Observe:
    """Records metrics and a JSON access log line (no query string, no body)."""

    def __init__(self, app: ASGIApp) -> None:
        """Wraps app."""
        self.app = app

    async def __call__(self, scope: Scope, receive: Receive, send: Send) -> None:
        """Handles one ASGI call."""
        if scope["type"] != "http":
            await self.app(scope, receive, send)
            return
        start, status = time.perf_counter(), 500

        async def capture(msg: Message) -> None:
            nonlocal status
            if msg["type"] == "http.response.start":
                status = msg["status"]
            await send(msg)

        try:
            await self.app(scope, receive, capture)
        finally:
            elapsed = time.perf_counter() - start
            route = scope.get("route")
            path = getattr(route, "path", "other")
            metrics.REQUESTS.labels(path, scope["method"], str(status)).inc()
            metrics.LATENCY.labels(path).observe(elapsed)
            if scope["path"] not in _QUIET:
                log.info(
                    "request",
                    extra={
                        "method": scope["method"],
                        "route": path,
                        "status": status,
                        "duration_ms": round(elapsed * 1000, 1),
                    },
                )
