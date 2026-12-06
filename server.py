#!/usr/bin/env python3
"""OpenMouth - turn a phone (with a Bluetooth mouse) into a Windows mouse.

The server does two things:

* serves the mobile web UI over plain HTTP;
* accepts pointer coordinates over a WebSocket and maps them onto the
  Windows virtual desktop with ``SetCursorPos``.

Only the Python standard library is used.  Run this file on the Windows
machine that should be controlled, from the interactive desktop session.
"""

from __future__ import annotations

import argparse
import base64
import hashlib
import json
import logging
import math
import mimetypes
import os
import socket
import struct
import sys
import threading
import time
from dataclasses import dataclass
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from typing import Any, Iterable
from urllib.parse import unquote, urlsplit

APP_NAME = "OpenMouth"
VERSION = "0.1.0"
STATIC_DIR = Path(__file__).resolve().parent / "static"

WS_GUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"
MAX_WS_MESSAGE = 16 * 1024
WS_IDLE_TIMEOUT = 75.0

LOG = logging.getLogger("openmouth")


# ---------------------------------------------------------------------------
# Windows mouse control
# ---------------------------------------------------------------------------

SM_XVIRTUALSCREEN = 76
SM_YVIRTUALSCREEN = 77
SM_CXVIRTUALSCREEN = 78
SM_CYVIRTUALSCREEN = 79

INPUT_MOUSE = 0
MOUSEEVENTF_LEFTDOWN = 0x0002
MOUSEEVENTF_LEFTUP = 0x0004
MOUSEEVENTF_RIGHTDOWN = 0x0008
MOUSEEVENTF_RIGHTUP = 0x0010
MOUSEEVENTF_MIDDLEDOWN = 0x0020
MOUSEEVENTF_MIDDLEUP = 0x0040
MOUSEEVENTF_WHEEL = 0x0800
MOUSEEVENTF_HWHEEL = 0x1000


@dataclass(frozen=True)
class ScreenBounds:
    """The Windows virtual desktop, in physical pixels."""

    left: int
    top: int
    width: int
    height: int

    def as_dict(self) -> dict[str, int]:
        return {
            "left": self.left,
            "top": self.top,
            "width": self.width,
            "height": self.height,
        }


def map_normalized(nx: float, ny: float, bounds: ScreenBounds) -> tuple[int, int]:
    """Map normalized viewport coordinates to virtual-desktop pixels.

    ``0, 0`` is the top-left pixel of the virtual desktop and ``1, 1`` is
    the bottom-right pixel.  Values outside 0..1 are clamped.
    """

    if not math.isfinite(nx):
        nx = 0.5
    if not math.isfinite(ny):
        ny = 0.5
    nx = min(1.0, max(0.0, float(nx)))
    ny = min(1.0, max(0.0, float(ny)))
    width = max(1, bounds.width)
    height = max(1, bounds.height)
    x = bounds.left + int(nx * (width - 1) + 0.5)
    y = bounds.top + int(ny * (height - 1) + 0.5)
    return x, y


class MouseController:
    """Thin, thread-safe wrapper around the Win32 mouse APIs."""

    BUTTON_FLAGS = {
        0: (MOUSEEVENTF_LEFTDOWN, MOUSEEVENTF_LEFTUP),
        1: (MOUSEEVENTF_MIDDLEDOWN, MOUSEEVENTF_MIDDLEUP),
        2: (MOUSEEVENTF_RIGHTDOWN, MOUSEEVENTF_RIGHTUP),
    }

    def __init__(self) -> None:
        if os.name != "nt":
            raise RuntimeError("OpenMouth currently supports Windows only.")

        import ctypes
        from ctypes import wintypes

        self._ctypes = ctypes
        self._wintypes = wintypes
        self._user32 = ctypes.WinDLL("user32", use_last_error=True)
        self._lock = threading.Lock()
        self._last_failure_log = 0.0
        self._failure_count = 0

        # Make GetSystemMetrics / SetCursorPos use physical pixels instead of
        # being scaled by a DPI-unaware process.
        self._enable_dpi_awareness()

        class MOUSEINPUT(ctypes.Structure):
            _fields_ = [
                ("dx", wintypes.LONG),
                ("dy", wintypes.LONG),
                ("mouseData", wintypes.DWORD),
                ("dwFlags", wintypes.DWORD),
                ("time", wintypes.DWORD),
                ("dwExtraInfo", ctypes.c_size_t),
            ]

        class _INPUTUNION(ctypes.Union):
            _fields_ = [("mi", MOUSEINPUT)]

        class INPUT(ctypes.Structure):
            _anonymous_ = ("u",)
            _fields_ = [("type", wintypes.DWORD), ("u", _INPUTUNION)]

        self._MOUSEINPUT = MOUSEINPUT
        self._INPUT = INPUT

        user32 = self._user32
        user32.SetCursorPos.argtypes = [ctypes.c_int, ctypes.c_int]
        user32.SetCursorPos.restype = wintypes.BOOL
        user32.GetCursorPos.argtypes = [ctypes.POINTER(wintypes.POINT)]
        user32.GetCursorPos.restype = wintypes.BOOL
        user32.SendInput.argtypes = [
            wintypes.UINT,
            ctypes.POINTER(INPUT),
            ctypes.c_int,
        ]
        user32.SendInput.restype = wintypes.UINT
        user32.GetSystemMetrics.argtypes = [ctypes.c_int]
        user32.GetSystemMetrics.restype = ctypes.c_int

        self.bounds = self._read_bounds()
        self._bounds_at = time.monotonic()
        self.injection_available = True
        self.injection_reason = ""
        LOG.info(
            "Windows virtual desktop: %dx%d at (%d,%d)",
            self.bounds.width,
            self.bounds.height,
            self.bounds.left,
            self.bounds.top,
        )
        self._probe_injection()

    def _enable_dpi_awareness(self) -> None:
        """Best-effort per-monitor-v2 DPI awareness."""

        user32 = self._user32
        try:
            # DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 == -4
            if user32.SetProcessDpiAwarenessContext(
                self._ctypes.c_void_p(-4)
            ):
                return
        except Exception:
            pass
        try:
            shcore = self._ctypes.WinDLL("shcore", use_last_error=True)
            shcore.SetProcessDpiAwareness(2)  # PROCESS_PER_MONITOR_DPI_AWARE
            return
        except Exception:
            pass
        try:
            user32.SetProcessDPIAware()
        except Exception:
            pass

    def _read_bounds(self) -> ScreenBounds:
        u = self._user32
        left = u.GetSystemMetrics(SM_XVIRTUALSCREEN)
        top = u.GetSystemMetrics(SM_YVIRTUALSCREEN)
        width = u.GetSystemMetrics(SM_CXVIRTUALSCREEN)
        height = u.GetSystemMetrics(SM_CYVIRTUALSCREEN)
        if width <= 0 or height <= 0:
            # Extremely defensive fallback for odd headless/RDP states.
            width = max(1, u.GetSystemMetrics(0))
            height = max(1, u.GetSystemMetrics(1))
            left = top = 0
        return ScreenBounds(left=left, top=top, width=width, height=height)

    def refresh_bounds(self) -> ScreenBounds:
        self.bounds = self._read_bounds()
        self._bounds_at = time.monotonic()
        return self.bounds

    def _probe_injection(self) -> None:
        """Check whether this process may move the cursor in its session.

        ``SetCursorPos`` is called with the current position, so a successful
        probe does not visibly move the pointer.  This catches the common
        mistake of starting the server in a non-interactive/other session.
        """

        point = self._wintypes.POINT()
        if not self._user32.GetCursorPos(self._ctypes.byref(point)):
            self._mark_injection_failure("GetCursorPos was denied")
            return
        self._ctypes.set_last_error(0)
        if not self._user32.SetCursorPos(point.x, point.y):
            code = self._ctypes.get_last_error()
            self._mark_injection_failure(
                f"SetCursorPos was denied in this desktop session (WinError {code})"
            )
            return
        self.injection_available = True

    def _mark_injection_failure(self, reason: str) -> None:
        self.injection_available = False
        self.injection_reason = reason
        LOG.warning(
            "Mouse injection is unavailable: %s. Start OpenMouth in the "
            "interactive desktop session you want to control.",
            reason,
        )

    def input_status(self) -> dict[str, Any]:
        return {
            "available": self.injection_available,
            "reason": self.injection_reason,
        }

    def cursor_position(self) -> tuple[int, int]:
        point = self._wintypes.POINT()
        with self._lock:
            ok = self._user32.GetCursorPos(self._ctypes.byref(point))
        if not ok:
            return -1, -1
        return int(point.x), int(point.y)

    def info(self) -> dict[str, Any]:
        bounds = self.refresh_bounds()
        x, y = self.cursor_position()
        return {
            "screen": bounds.as_dict(),
            "cursor": {"x": x, "y": y},
            "input": self.input_status(),
        }

    def _warn_failure(self, operation: str, code: int) -> None:
        self._failure_count += 1
        now = time.monotonic()
        if now - self._last_failure_log > 5.0:
            suppressed = self._failure_count - 1
            suffix = f" ({suppressed} similar failures suppressed)" if suppressed else ""
            LOG.warning(
                "%s failed (WinError %s); is this server running in the "
                "interactive desktop session?%s",
                operation,
                code,
                suffix,
            )
            self._last_failure_log = now
            self._failure_count = 0

    def move_normalized(self, nx: float, ny: float) -> tuple[int, int]:
        if time.monotonic() - self._bounds_at > 2.0:
            self.refresh_bounds()
        x, y = map_normalized(nx, ny, self.bounds)
        with self._lock:
            ok = self._user32.SetCursorPos(x, y)
            if not ok:
                code = self._ctypes.get_last_error()
        if not ok:
            self._warn_failure("SetCursorPos", code)
            self.injection_available = False
            self.injection_reason = f"SetCursorPos was denied (WinError {code})"
        else:
            self.injection_available = True
            self.injection_reason = ""
        return x, y

    def _send_mouse_input(self, flags: int, mouse_data: int = 0) -> bool:
        inp = self._INPUT()
        inp.type = INPUT_MOUSE
        inp.mi.dx = 0
        inp.mi.dy = 0
        inp.mi.mouseData = mouse_data & 0xFFFFFFFF
        inp.mi.dwFlags = flags
        inp.mi.time = 0
        inp.mi.dwExtraInfo = 0
        with self._lock:
            sent = self._user32.SendInput(
                1, self._ctypes.byref(inp), self._ctypes.sizeof(self._INPUT)
            )
            if sent != 1:
                code = self._ctypes.get_last_error()
            else:
                code = 0
        if sent != 1:
            self._warn_failure("SendInput", code)
            self.injection_available = False
            self.injection_reason = f"SendInput was denied (WinError {code})"
            return False
        self.injection_available = True
        self.injection_reason = ""
        return True

    def button(self, button: int, down: bool) -> bool:
        flags = self.BUTTON_FLAGS.get(button)
        if flags is None:
            return False
        return self._send_mouse_input(flags[0] if down else flags[1])

    def wheel(self, delta: int, horizontal: bool = False) -> bool:
        return self._send_mouse_input(
            MOUSEEVENTF_HWHEEL if horizontal else MOUSEEVENTF_WHEEL,
            int(delta) & 0xFFFFFFFF,
        )


# ---------------------------------------------------------------------------
# Minimal RFC 6455 server implementation
# ---------------------------------------------------------------------------


class WebSocketError(Exception):
    """Raised when a peer sends an invalid WebSocket frame."""


def websocket_accept(key: str) -> str:
    digest = hashlib.sha1((key + WS_GUID).encode("ascii")).digest()
    return base64.b64encode(digest).decode("ascii")


def encode_ws_frame(opcode: int, payload: bytes = b"", fin: bool = True) -> bytes:
    """Encode an unmasked (server-to-client) WebSocket frame."""

    length = len(payload)
    header = bytearray()
    header.append((0x80 if fin else 0x00) | (opcode & 0x0F))
    if length < 126:
        header.append(length)
    elif length < 65536:
        header.append(126)
        header.extend(struct.pack("!H", length))
    else:
        header.append(127)
        header.extend(struct.pack("!Q", length))
    return bytes(header) + payload


def read_exact(stream: Any, count: int) -> bytes:
    chunks = bytearray()
    while len(chunks) < count:
        chunk = stream.read(count - len(chunks))
        if not chunk:
            raise EOFError("connection closed while reading a frame")
        chunks.extend(chunk)
    return bytes(chunks)


def read_ws_frame(stream: Any) -> tuple[bool, int, bytes]:
    """Read one masked client frame.  Returns (fin, opcode, payload)."""

    first, second = read_exact(stream, 2)
    fin = bool(first & 0x80)
    if first & 0x70:
        raise WebSocketError("reserved bits are not supported")
    opcode = first & 0x0F
    masked = bool(second & 0x80)
    if not masked:
        raise WebSocketError("client frames must be masked")

    length = second & 0x7F
    if length == 126:
        (length,) = struct.unpack("!H", read_exact(stream, 2))
    elif length == 127:
        (length,) = struct.unpack("!Q", read_exact(stream, 8))
        if length & (1 << 63):
            raise WebSocketError("invalid 64-bit payload length")

    if length > MAX_WS_MESSAGE:
        raise WebSocketError("message too large")

    mask = read_exact(stream, 4)
    payload = bytearray(read_exact(stream, length))
    for index in range(length):
        payload[index] ^= mask[index & 3]
    return fin, opcode, bytes(payload)


# ---------------------------------------------------------------------------
# HTTP + WebSocket request handler
# ---------------------------------------------------------------------------


def resolve_static(static_dir: Path, url_path: str) -> Path | None:
    """Resolve a URL path to a file inside static_dir, safely."""

    try:
        decoded = unquote(urlsplit(url_path).path)
    except Exception:
        return None
    if decoded in ("", "/"):
        decoded = "/index.html"
    rel = decoded.lstrip("/")
    if not rel:
        return None
    try:
        root = static_dir.resolve()
        candidate = (root / rel).resolve()
    except (OSError, ValueError):
        return None
    if candidate != root and root not in candidate.parents:
        return None
    if not candidate.is_file():
        return None
    return candidate


class OpenMouthHandler(BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.1"
    server_version = f"{APP_NAME}/{VERSION}"
    sys_version = ""
    timeout = 30

    # -- HTTP ---------------------------------------------------------

    def do_GET(self) -> None:  # noqa: N802 (BaseHTTPRequestHandler API)
        self._route(head=False)

    def do_HEAD(self) -> None:  # noqa: N802
        self._route(head=True)

    def _route(self, head: bool) -> None:
        path = urlsplit(self.path).path

        if path == "/ws":
            self._handle_websocket()
            return
        if path == "/api/info":
            self._serve_info(head)
            return
        if path == "/health":
            self._send_bytes(
                b"ok\n", "text/plain; charset=utf-8", head=head, cache=False
            )
            return
        if path == "/favicon.ico":
            favicon = self.server.static_dir / "favicon.svg"  # type: ignore[attr-defined]
            if favicon.is_file():
                self._send_bytes(
                    favicon.read_bytes(),
                    "image/svg+xml",
                    head=head,
                    cache=True,
                )
                return

        static_file = resolve_static(self.server.static_dir, self.path)  # type: ignore[attr-defined]
        if static_file is None:
            self._send_text("Not found\n", 404)
            return

        content_type, _ = mimetypes.guess_type(static_file.name)
        if static_file.suffix == ".js":
            content_type = "text/javascript; charset=utf-8"
        elif static_file.suffix == ".css":
            content_type = "text/css; charset=utf-8"
        elif static_file.suffix == ".html":
            content_type = "text/html; charset=utf-8"
        elif static_file.suffix == ".svg":
            content_type = "image/svg+xml"
        elif not content_type:
            content_type = "application/octet-stream"

        try:
            data = static_file.read_bytes()
        except OSError:
            self._send_text("Not found\n", 404)
            return
        self._send_bytes(data, content_type, head=head, cache=False)

    def _serve_info(self, head: bool) -> None:
        with self.server.clients_lock:  # type: ignore[attr-defined]
            clients = len(self.server.clients)  # type: ignore[attr-defined]
        info = self.server.controller.info()  # type: ignore[attr-defined]
        payload = json.dumps(
            {
                "name": APP_NAME,
                "version": VERSION,
                "screen": info["screen"],
                "cursor": info["cursor"],
                "input": info["input"],
                "clients": clients,
            },
            separators=(",", ":"),
        ).encode("utf-8")
        self._send_bytes(
            payload,
            "application/json; charset=utf-8",
            head=head,
            cache=False,
        )

    def _common_headers(self, content_type: str, cache: bool) -> None:
        self.send_header("Content-Type", content_type)
        self.send_header("X-Content-Type-Options", "nosniff")
        self.send_header("Referrer-Policy", "no-referrer")
        self.send_header(
            "Content-Security-Policy",
            "default-src 'self'; connect-src 'self' ws: wss:; "
            "img-src 'self' data:; style-src 'self' 'unsafe-inline'; "
            "script-src 'self'; base-uri 'none'; form-action 'none'; "
            "frame-ancestors 'none'",
        )
        self.send_header(
            "Permissions-Policy",
            "fullscreen=(self), wake-lock=(self)",
        )
        self.send_header(
            "Cache-Control",
            "public, max-age=3600" if cache else "no-store",
        )

    def _send_bytes(
        self, data: bytes, content_type: str, *, head: bool, cache: bool
    ) -> None:
        self.send_response(200)
        self._common_headers(content_type, cache)
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        if not head:
            self.wfile.write(data)

    def _send_text(self, text: str, status: int) -> None:
        data = text.encode("utf-8")
        self.send_response(status)
        self._common_headers("text/plain; charset=utf-8", cache=False)
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def log_message(self, fmt: str, *args: Any) -> None:
        # Static asset requests are noisy; only log unusual responses.
        try:
            status = int(args[1]) if len(args) > 1 else 0
        except (TypeError, ValueError):
            status = 0
        if status >= 400:
            LOG.warning("%s - %s", self.address_string(), fmt % args)
        else:
            LOG.debug("%s - %s", self.address_string(), fmt % args)

    # -- WebSocket ----------------------------------------------------

    def _origin_allowed(self) -> bool:
        """Reject cross-site WebSocket connections from other web pages."""

        origin = self.headers.get("Origin")
        if not origin:
            return True  # Native clients do not send Origin.
        try:
            origin_netloc = urlsplit(origin).netloc.lower()
        except Exception:
            return False
        host = (self.headers.get("Host") or "").lower()
        return bool(host) and origin_netloc == host

    def _handle_websocket(self) -> None:
        connection = self.headers.get("Connection", "")
        upgrade = self.headers.get("Upgrade", "")
        version = self.headers.get("Sec-WebSocket-Version", "")
        key = self.headers.get("Sec-WebSocket-Key", "")

        if (
            "websocket" not in upgrade.lower()
            or "upgrade" not in connection.lower()
            or version != "13"
            or not key
        ):
            self._send_text("WebSocket upgrade required\n", 400)
            return
        if not self._origin_allowed():
            LOG.warning(
                "Rejected WebSocket from origin %r (Host: %r)",
                self.headers.get("Origin"),
                self.headers.get("Host"),
            )
            self._send_text("Forbidden origin\n", 403)
            return

        accept = websocket_accept(key)
        response = (
            "HTTP/1.1 101 Switching Protocols\r\n"
            "Upgrade: websocket\r\n"
            "Connection: Upgrade\r\n"
            f"Sec-WebSocket-Accept: {accept}\r\n"
            "\r\n"
        )
        try:
            self.connection.setsockopt(socket.IPPROTO_TCP, socket.TCP_NODELAY, 1)
            self.connection.settimeout(WS_IDLE_TIMEOUT)
            self.wfile.write(response.encode("ascii"))
            self.wfile.flush()
        except OSError:
            return

        self.close_connection = True
        self._ws_ready = True
        self._pressed_buttons: set[int] = set()
        self._client_registered = False

        try:
            self.server.register_client(self.connection)  # type: ignore[attr-defined]
            self._client_registered = True
            controller: MouseController = self.server.controller  # type: ignore[attr-defined]
            LOG.info(
                "Controller connected: %s (UA: %s)",
                self.client_address[0],
                (self.headers.get("User-Agent") or "unknown")[:100],
            )
            self._send_json(
                {
                    "type": "welcome",
                    "name": APP_NAME,
                    "version": VERSION,
                    "screen": controller.bounds.as_dict(),
                    "input": controller.input_status(),
                }
            )

            while True:
                opcode, payload = self._receive_message()
                if opcode == 8:
                    break
                if opcode != 1:
                    continue
                self._handle_ws_message(payload, controller)
        except (EOFError, ConnectionError, TimeoutError, socket.timeout):
            LOG.debug("WebSocket disconnected: %s", self.client_address[0])
        except WebSocketError as exc:
            LOG.debug("WebSocket protocol error from %s: %s", self.client_address[0], exc)
            self._try_send_close(1002)
        except OSError as exc:
            LOG.debug("WebSocket I/O error from %s: %s", self.client_address[0], exc)
        except Exception:
            LOG.exception("Unexpected WebSocket handler error")
        finally:
            for button in list(self._pressed_buttons):
                try:
                    self.server.controller.button(button, False)  # type: ignore[attr-defined]
                except Exception:
                    pass
                self._pressed_buttons.discard(button)
            if self._client_registered:
                self.server.unregister_client(self.connection)  # type: ignore[attr-defined]
                LOG.info("Controller disconnected: %s", self.client_address[0])

    def _receive_message(self) -> tuple[int, bytes]:
        fragments: list[bytes] = []
        message_opcode: int | None = None
        total = 0
        while True:
            fin, opcode, payload = read_ws_frame(self.rfile)

            if opcode in (8, 9, 10):
                if not fin or len(payload) > 125:
                    raise WebSocketError("invalid control frame")
                if opcode == 8:
                    try:
                        self._send_frame(8, payload[:125])
                    except OSError:
                        pass
                    return 8, payload
                if opcode == 9:
                    self._send_frame(10, payload)
                # opcode 10 (pong) needs no action.
                continue

            if opcode in (1, 2):
                if message_opcode is not None:
                    raise WebSocketError("new message before fragmented message ended")
                if fin:
                    return opcode, payload
                message_opcode = opcode
                fragments = [payload]
                total = len(payload)
                continue

            if opcode == 0:
                if message_opcode is None:
                    raise WebSocketError("unexpected continuation frame")
                fragments.append(payload)
                total += len(payload)
                if total > MAX_WS_MESSAGE:
                    raise WebSocketError("message too large")
                if fin:
                    return message_opcode, b"".join(fragments)
                continue

            raise WebSocketError(f"unsupported opcode {opcode}")

    def _handle_ws_message(self, payload: bytes, controller: MouseController) -> None:
        try:
            message = json.loads(payload.decode("utf-8"))
        except (UnicodeDecodeError, json.JSONDecodeError):
            self._send_json({"type": "error", "message": "invalid JSON"})
            return
        if not isinstance(message, dict):
            self._send_json({"type": "error", "message": "expected an object"})
            return

        kind = message.get("type")
        if kind == "ping":
            self._send_json({"type": "pong", "t": message.get("t")})
            return
        if kind == "hello":
            viewport = message.get("viewport")
            LOG.info(
                "Client %s viewport: %s, dpr=%s",
                self.client_address[0],
                viewport,
                message.get("devicePixelRatio"),
            )
            self._send_json(
                {
                    "type": "hello",
                    "screen": controller.bounds.as_dict(),
                    "input": controller.input_status(),
                    "clients": self.server.client_count(),  # type: ignore[attr-defined]
                }
            )
            return

        x, y = self._coerce_point(message)

        if kind == "button":
            button = message.get("button")
            action = message.get("action")
            if (
                button not in (0, 1, 2)
                or isinstance(button, bool)
                or action not in ("down", "up")
            ):
                self._send_json({"type": "error", "message": "invalid button event"})
                return
            down = action == "down"
            if x is None or y is None:
                if down:
                    self._send_json(
                        {"type": "error", "message": "invalid coordinates"}
                    )
                    return
                # Even without coordinates, never leave a button stuck down.
                if self.server.controller.button(button, False):  # type: ignore[attr-defined]
                    self._pressed_buttons.discard(button)
                return
            controller.move_normalized(x, y)
            if controller.button(button, down):
                if down:
                    self._pressed_buttons.add(button)
                else:
                    self._pressed_buttons.discard(button)
            return

        if x is None or y is None:
            self._send_json({"type": "error", "message": "invalid coordinates"})
            return

        if kind == "move":
            controller.move_normalized(x, y)
            return

        if kind == "wheel":
            try:
                delta = int(message.get("delta", 0))
            except (TypeError, ValueError):
                delta = 0
            delta = max(-1200, min(1200, delta))
            horizontal = bool(message.get("horizontal", False))
            if delta:
                controller.move_normalized(x, y)
                controller.wheel(delta, horizontal=horizontal)
            return

        self._send_json({"type": "error", "message": f"unknown type {kind!r}"})

    @staticmethod
    def _coerce_point(message: dict[str, Any]) -> tuple[float | None, float | None]:
        try:
            x = float(message["x"])
            y = float(message["y"])
        except (KeyError, TypeError, ValueError):
            return None, None
        if not (math.isfinite(x) and math.isfinite(y)):
            return None, None
        return min(1.0, max(0.0, x)), min(1.0, max(0.0, y))

    def _send_json(self, obj: dict[str, Any]) -> None:
        payload = json.dumps(obj, separators=(",", ":"), ensure_ascii=False)
        self._send_frame(1, payload.encode("utf-8"))

    def _send_frame(self, opcode: int, payload: bytes = b"") -> None:
        self.wfile.write(encode_ws_frame(opcode, payload))
        self.wfile.flush()

    def _try_send_close(self, code: int) -> None:
        try:
            self._send_frame(8, struct.pack("!H", code))
        except OSError:
            pass


# ---------------------------------------------------------------------------
# Server
# ---------------------------------------------------------------------------


class OpenMouthServer(ThreadingHTTPServer):
    daemon_threads = True
    allow_reuse_address = True
    request_queue_size = 64

    def __init__(
        self,
        server_address: tuple[str, int],
        controller: MouseController,
        static_dir: Path = STATIC_DIR,
    ) -> None:
        self.controller = controller
        self.static_dir = static_dir
        self.clients: set[Any] = set()
        self.clients_lock = threading.Lock()
        self.started_at = time.time()
        super().__init__(server_address, OpenMouthHandler)

    def register_client(self, connection: Any) -> None:
        with self.clients_lock:
            self.clients.add(connection)

    def unregister_client(self, connection: Any) -> None:
        with self.clients_lock:
            self.clients.discard(connection)

    def client_count(self) -> int:
        with self.clients_lock:
            return len(self.clients)

    def handle_error(self, request: Any, client_address: Any) -> None:
        exc = sys.exc_info()[1]
        if isinstance(exc, (ConnectionResetError, ConnectionAbortedError, BrokenPipeError)):
            LOG.debug("Connection reset by %s", client_address[0])
            return
        super().handle_error(request, client_address)


def local_ipv4_addresses() -> list[str]:
    """Best-effort list of LAN IPv4 addresses.

    UDP ``connect`` is used only to ask the OS which local source address
    would be selected for a route; it does not send packets or contact these
    destinations.
    """

    found: set[str] = set()
    for destination in (("8.8.8.8", 80), ("1.1.1.1", 80)):
        sock = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
        try:
            sock.connect(destination)
            found.add(sock.getsockname()[0])
        except OSError:
            pass
        finally:
            sock.close()

    try:
        hostname = socket.gethostname()
        for item in socket.getaddrinfo(hostname, None, socket.AF_INET):
            found.add(item[4][0])
    except OSError:
        pass

    result = []
    for address in found:
        if address.startswith("127.") or address == "0.0.0.0":
            continue
        if address.startswith("169.254."):
            continue
        result.append(address)
    return sorted(result)


def format_urls(host: str, port: int) -> Iterable[str]:
    if host in ("0.0.0.0", "::", ""):
        yield f"http://127.0.0.1:{port}"
        for address in local_ipv4_addresses():
            yield f"http://{address}:{port}"
    else:
        yield f"http://{host}:{port}"


def print_banner(host: str, port: int) -> None:
    urls = list(dict.fromkeys(format_urls(host, port)))
    print()
    print(f"  {APP_NAME} {VERSION}  |  phone -> Windows mouse")
    print("  " + "-" * 52)
    if urls:
        print(f"  Open on your phone : {urls[0] if len(urls) == 1 else urls[0]}")
        for extra in urls[1:]:
            print(f"                       {extra}")
    print("  Same Wi-Fi as this PC. Allow the firewall prompt (Private).")
    print("  Press Ctrl+C to stop.")
    print(flush=True)


def parse_args(argv: list[str] | None = None) -> argparse.Namespace:
    parser = argparse.ArgumentParser(
        description="Serve a web UI that moves the Windows mouse."
    )
    parser.add_argument(
        "--host",
        default="0.0.0.0",
        help="interface to bind (default: 0.0.0.0, all interfaces)",
    )
    parser.add_argument(
        "--port",
        type=int,
        default=8080,
        help="HTTP/WebSocket port (default: 8080)",
    )
    parser.add_argument(
        "--verbose", action="store_true", help="enable debug logging"
    )
    parser.add_argument("--version", action="version", version=f"{APP_NAME} {VERSION}")
    return parser.parse_args(argv)


def main(argv: list[str] | None = None) -> int:
    args = parse_args(argv)
    logging.basicConfig(
        level=logging.DEBUG if args.verbose else logging.INFO,
        format="[%(asctime)s] %(levelname)-7s %(message)s",
        datefmt="%H:%M:%S",
    )

    if os.name != "nt":
        LOG.error("OpenMouth only supports Windows (it uses the Win32 mouse API).")
        return 2

    try:
        controller = MouseController()
    except Exception:
        LOG.exception("Could not initialize the Windows mouse controller")
        return 1

    try:
        server = OpenMouthServer((args.host, args.port), controller)
    except (OSError, OverflowError) as exc:
        LOG.error("Could not listen on %s:%s: %s", args.host, args.port, exc)
        LOG.error("Try another port, for example: python server.py --port 8081")
        return 1

    print_banner(args.host, server.server_address[1])
    LOG.info(
        "Mouse control API ready. Note: run this in the interactive desktop "
        "session of the PC you want to control."
    )

    try:
        server.serve_forever(poll_interval=0.25)
    except KeyboardInterrupt:
        print("\nStopping...")
    finally:
        server.shutdown()
        server.server_close()
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
