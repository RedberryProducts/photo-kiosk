#!/usr/bin/python3 -I
"""Serve the latest FC-22 sample independently of I2C and HTTP delays."""

import fcntl
import json
import subprocess
import sys
import threading
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

DEVICE = "/dev/i2c-1"
I2C_SLAVE = 0x0703
MAX_AGE = 1.5


def read_adc():
    with open(DEVICE, "r+b", buffering=0) as adc:
        fcntl.ioctl(adc, I2C_SLAVE, 0x49)
        if adc.write(b"\x01\xc3\x83") != 3:
            raise OSError("short configuration write")
        time.sleep(0.02)
        if adc.write(b"\x00") != 1:
            raise OSError("short register write")
        data = adc.read(2)
        if len(data) != 2:
            raise OSError("short conversion read")
        return int.from_bytes(data, "big", signed=True)


def sample():
    # Isolate blocking driver calls. Each attempt opens a fresh descriptor.
    result = subprocess.run(
        [sys.executable, "-I", "-S", __file__, "--read"],
        capture_output=True, timeout=1,
    )
    if result.returncode:
        raise OSError(result.stderr.decode().strip() or "reader exited")
    return int(result.stdout)


class SensorServer(ThreadingHTTPServer):
    latest = None
    request_queue_size = 32
    offline = False

    def poll(self):
        try:
            raw = sample()
        except (OSError, ValueError, subprocess.TimeoutExpired) as error:
            if not self.offline:
                print(f"Sensor unavailable: {error}", file=sys.stderr)
            self.latest = None
            self.offline = True
            return

        if self.latest is None:
            print("Sensor connected", file=sys.stderr)
        self.offline = False
        # Publish a complete immutable snapshot in one assignment.
        self.latest = time.monotonic(), {
            "raw": raw,
            "adc_voltage": raw / 8000,
            "fc22_voltage": raw / 4000,
        }


class Handler(BaseHTTPRequestHandler):
    timeout = 3

    def do_GET(self):
        if self.path != "/":
            self.send_error(404)
            return
        latest = self.server.latest
        if latest is None or time.monotonic() - latest[0] >= MAX_AGE:
            status, payload = 503, {"error": "sensor unavailable"}
        else:
            status, payload = 200, latest[1]
        body = json.dumps(payload).encode()
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Cache-Control", "no-store")
        self.send_header("Access-Control-Allow-Origin", "*")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def log_message(self, format, *args):
        # Avoid filling diskless Alpine's /tmp with per-request logs.
        pass


def serve():
    with SensorServer(("0.0.0.0", 8081), Handler) as server:
        http = threading.Thread(target=server.serve_forever, daemon=True)
        http.start()
        while http.is_alive():
            server.poll()
            time.sleep(0.5)
        raise RuntimeError("HTTP server stopped")


if __name__ == "__main__":
    if sys.argv[1:] == ["--read"]:
        try:
            print(read_adc())
        except OSError as error:
            sys.exit(str(error))
    else:
        serve()
