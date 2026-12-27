from datetime import datetime, timezone
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import json
import os
import signal
import sys
import uuid
from urllib.parse import urlparse

CORRELATION_ID_HEADER = "X-Correlation-ID"
MAX_BODY_BYTES = 1024 * 1024  # 1 MiB

PORT = int(os.getenv("PORT", "8080"))
SERVICE_NAME = os.getenv("SERVICE_NAME", "dev-root-example")
SERVICE_VERSION = os.getenv("SERVICE_VERSION", "1.0.0")
ENVIRONMENT = os.getenv("ENVIRONMENT", "development")


def utc_now() -> str:
    return datetime.now(timezone.utc).isoformat().replace("+00:00", "Z")


def log_json(level: str, message: str, **extra) -> None:
    record = {
        "time": utc_now(),
        "level": level,
        "msg": message,
        "service": SERVICE_NAME,
        **extra,
    }
    print(json.dumps(record), flush=True)


class ExampleHandler(BaseHTTPRequestHandler):
    def log_message(self, format: str, *args) -> None:  # noqa: A002
        log_json("INFO", format % args)

    def _correlation_id(self) -> str:
        incoming = self.headers.get(CORRELATION_ID_HEADER, "").strip()
        return incoming if incoming else f"py-{uuid.uuid4()}"

    def _send_json(self, status: int, payload: dict, correlation_id: str) -> None:
        body = json.dumps(payload).encode("utf-8")
        self.send_response(status)
        self.send_header("Content-Type", "application/json; charset=utf-8")
        self.send_header("Content-Length", str(len(body)))
        self.send_header(CORRELATION_ID_HEADER, correlation_id)
        self.end_headers()
        self.wfile.write(body)

    def do_GET(self) -> None:  # noqa: N802
        cid = self._correlation_id()
        path = urlparse(self.path).path

        if path == "/live":
            self._send_json(
                200,
                {
                    "status": "ok",
                    "service": SERVICE_NAME,
                    "probe": "liveness",
                    "timestamp": utc_now(),
                },
                cid,
            )
            return

        if path == "/health":
            self._send_json(
                200,
                {
                    "status": "ok",
                    "service": SERVICE_NAME,
                    "probe": "readiness",
                    "timestamp": utc_now(),
                },
                cid,
            )
            return

        if path == "/v1/hello":
            self._send_json(
                200,
                {
                    "message": f"hello from {SERVICE_NAME}",
                    "runtime": "python",
                    "service": SERVICE_NAME,
                    "version": SERVICE_VERSION,
                    "environment": ENVIRONMENT,
                    "correlationId": cid,
                    "timestamp": utc_now(),
                },
                cid,
            )
            return

        if path == "/v1/echo":
            self._send_json(405, {"error": "method not allowed"}, cid)
            return

        self._send_json(404, {"error": "not found"}, cid)

    def do_POST(self) -> None:  # noqa: N802
        cid = self._correlation_id()
        path = urlparse(self.path).path

        if path != "/v1/echo":
            if path in ("/live", "/health", "/v1/hello"):
                self._send_json(405, {"error": "method not allowed"}, cid)
            else:
                self._send_json(404, {"error": "not found"}, cid)
            return

        try:
            length = int(self.headers.get("Content-Length", "0"))
        except ValueError:
            self._send_json(400, {"error": "invalid Content-Length header"}, cid)
            return

        if length < 0 or length > MAX_BODY_BYTES:
            self._send_json(413, {"error": "request body too large"}, cid)
            return

        raw = self.rfile.read(length)
        try:
            payload = json.loads(raw.decode("utf-8"))
        except (UnicodeDecodeError, json.JSONDecodeError):
            self._send_json(400, {"error": "invalid JSON body"}, cid)
            return

        self._send_json(
            200,
            {
                "service": SERVICE_NAME,
                "runtime": "python",
                "correlationId": cid,
                "payload": payload,
                "timestamp": utc_now(),
            },
            cid,
        )


def main() -> None:
    server = ThreadingHTTPServer(("0.0.0.0", PORT), ExampleHandler)

    def _shutdown(signum, _frame) -> None:
        log_json("INFO", "shutting down server", signal=signum)
        server.shutdown()
        sys.exit(0)

    signal.signal(signal.SIGINT, _shutdown)
    signal.signal(signal.SIGTERM, _shutdown)

    log_json("INFO", "starting server", port=PORT, version=SERVICE_VERSION)
    server.serve_forever()


if __name__ == "__main__":
    main()
