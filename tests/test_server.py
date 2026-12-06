from __future__ import annotations

import base64
import http.client
import io
import json
import os
import socket
import struct
import threading
import time
import unittest

import server
from server import (
    OpenMouthServer,
    ScreenBounds,
    encode_ws_frame,
    map_normalized,
    read_ws_frame,
    resolve_static,
)


class FakeController:
    bounds = ScreenBounds(left=-100, top=50, width=1000, height=800)

    def __init__(self) -> None:
        self.moves: list[tuple[float, float]] = []
        self.buttons: list[tuple[int, bool]] = []
        self.wheels: list[tuple[int, bool]] = []
        self.released: list[tuple[int, bool]] = []

    def info(self):
        return {
            "screen": self.bounds.as_dict(),
            "cursor": {"x": 0, "y": 0},
            "input": self.input_status(),
        }

    def input_status(self):
        return {"available": True, "reason": ""}

    def move_normalized(self, nx, ny):
        self.moves.append((nx, ny))
        return map_normalized(nx, ny, self.bounds)

    def button(self, button, down):
        self.buttons.append((button, down))
        return True

    def wheel(self, delta, horizontal=False):
        self.wheels.append((delta, horizontal))
        return True


def client_ws_frame(opcode: int, payload: bytes = b"") -> bytes:
    mask = os.urandom(4)
    length = len(payload)
    header = bytearray([0x80 | opcode])
    if length < 126:
        header.append(0x80 | length)
    elif length < 65536:
        header.append(0x80 | 126)
        header.extend(struct.pack("!H", length))
    else:
        header.append(0x80 | 127)
        header.extend(struct.pack("!Q", length))
    header.extend(mask)
    masked = bytes(byte ^ mask[index & 3] for index, byte in enumerate(payload))
    return bytes(header) + masked


def recv_exact(sock: socket.socket, count: int) -> bytes:
    data = bytearray()
    while len(data) < count:
        chunk = sock.recv(count - len(data))
        if not chunk:
            raise EOFError("socket closed")
        data.extend(chunk)
    return bytes(data)


def recv_server_frame(sock: socket.socket) -> tuple[int, bytes]:
    first, second = recv_exact(sock, 2)
    opcode = first & 0x0F
    length = second & 0x7F
    if length == 126:
        (length,) = struct.unpack("!H", recv_exact(sock, 2))
    elif length == 127:
        (length,) = struct.unpack("!Q", recv_exact(sock, 8))
    return opcode, recv_exact(sock, length)


class WebSocketTestClient:
    def __init__(self, host: str, port: int, origin: str | None = None):
        self.sock = socket.create_connection((host, port), timeout=3)
        key = base64.b64encode(os.urandom(16)).decode("ascii")
        lines = [
            "GET /ws HTTP/1.1",
            f"Host: {host}:{port}",
            "Upgrade: websocket",
            "Connection: Upgrade",
            f"Sec-WebSocket-Key: {key}",
            "Sec-WebSocket-Version: 13",
        ]
        if origin is not None:
            lines.append(f"Origin: {origin}")
        request = "\r\n".join(lines) + "\r\n\r\n"
        self.sock.sendall(request.encode("ascii"))
        response = b""
        while b"\r\n\r\n" not in response:
            chunk = self.sock.recv(1)
            if not chunk:
                raise EOFError("server closed during WebSocket handshake")
            response += chunk
        header = response[:-4]
        self.status = int(header.split(b" ", 2)[1])

    def send_json(self, obj):
        self.sock.sendall(client_ws_frame(1, json.dumps(obj).encode("utf-8")))

    def recv_json(self):
        opcode, payload = recv_server_frame(self.sock)
        if opcode != 1:
            raise AssertionError(f"expected text frame, got opcode {opcode}")
        return json.loads(payload.decode("utf-8"))

    def close(self):
        try:
            self.sock.sendall(client_ws_frame(8, struct.pack("!H", 1000)))
        except OSError:
            pass
        try:
            self.sock.close()
        except OSError:
            pass


class CoordinateTests(unittest.TestCase):
    def test_maps_corners_and_center(self):
        bounds = ScreenBounds(-1920, 120, 1920, 1080)
        self.assertEqual(map_normalized(0, 0, bounds), (-1920, 120))
        self.assertEqual(map_normalized(1, 1, bounds), (-1, 1199))
        self.assertEqual(map_normalized(0.5, 0.5, bounds), (-960, 660))

    def test_clamps_and_handles_non_finite(self):
        bounds = ScreenBounds(0, 0, 100, 50)
        self.assertEqual(map_normalized(-2, 3, bounds), (0, 49))
        self.assertEqual(map_normalized(float("nan"), float("inf"), bounds), (50, 25))

    def test_single_pixel_screen(self):
        self.assertEqual(map_normalized(1, 1, ScreenBounds(10, 20, 1, 1)), (10, 20))


class StaticPathTests(unittest.TestCase):
    def test_index_and_assets_resolve(self):
        self.assertEqual(resolve_static(server.STATIC_DIR, "/").name, "index.html")
        self.assertEqual(resolve_static(server.STATIC_DIR, "/app.js").name, "app.js")

    def test_traversal_is_rejected(self):
        self.assertIsNone(resolve_static(server.STATIC_DIR, "/../server.py"))
        self.assertIsNone(resolve_static(server.STATIC_DIR, "/%2e%2e/server.py"))
        self.assertIsNone(resolve_static(server.STATIC_DIR, "/..%5cserver.py"))


class FrameTests(unittest.TestCase):
    def test_round_trip_masked_frame(self):
        payload = b'{"type":"move","x":0.25,"y":0.75}'
        raw = client_ws_frame(1, payload)
        fin, opcode, decoded = read_ws_frame(io.BytesIO(raw))
        self.assertTrue(fin)
        self.assertEqual(opcode, 1)
        self.assertEqual(decoded, payload)

    def test_large_server_frame_header(self):
        encoded = encode_ws_frame(1, b"x" * 300)
        self.assertEqual(encoded[0], 0x81)
        self.assertEqual(encoded[1], 126)
        self.assertEqual(struct.unpack("!H", encoded[2:4])[0], 300)
        self.assertTrue(encoded.endswith(b"x" * 300))

    def test_rejects_unmasked_client_frame(self):
        raw = encode_ws_frame(1, b"{}")  # server frame is unmasked
        with self.assertRaises(server.WebSocketError):
            read_ws_frame(io.BytesIO(raw))


class ServerIntegrationTests(unittest.TestCase):
    def setUp(self):
        self.controller = FakeController()
        self.httpd = OpenMouthServer(("127.0.0.1", 0), self.controller)
        self.port = self.httpd.server_address[1]
        self.thread = threading.Thread(target=self.httpd.serve_forever, daemon=True)
        self.thread.start()

    def tearDown(self):
        self.httpd.shutdown()
        self.httpd.server_close()
        self.thread.join(timeout=3)

    def http_get(self, path: str):
        conn = http.client.HTTPConnection("127.0.0.1", self.port, timeout=3)
        conn.request("GET", path)
        response = conn.getresponse()
        body = response.read()
        conn.close()
        return response.status, response.getheaders(), body

    def test_serves_index_and_info(self):
        status, headers, body = self.http_get("/")
        self.assertEqual(status, 200)
        self.assertIn(b"OPENMOUTH", body)
        header_map = {name.lower(): value for name, value in headers}
        self.assertIn("text/html", header_map["content-type"])

        status, _, body = self.http_get("/api/info")
        self.assertEqual(status, 200)
        info = json.loads(body)
        self.assertEqual(info["name"], "OpenMouth")
        self.assertEqual(info["screen"]["width"], 1000)
        self.assertTrue(info["input"]["available"])

    def test_wrong_origin_is_forbidden(self):
        client = WebSocketTestClient(
            "127.0.0.1",
            self.port,
            origin="http://evil.example",
        )
        self.assertEqual(client.status, 403)
        client.close()

    def test_websocket_moves_clicks_and_wheels(self):
        origin = f"http://127.0.0.1:{self.port}"
        client = WebSocketTestClient("127.0.0.1", self.port, origin=origin)
        self.assertEqual(client.status, 101)

        welcome = client.recv_json()
        self.assertEqual(welcome["type"], "welcome")
        self.assertEqual(welcome["screen"]["width"], 1000)
        self.assertTrue(welcome["input"]["available"])

        client.send_json({"type": "hello", "viewport": {"width": 390, "height": 844}})
        self.assertEqual(client.recv_json()["type"], "hello")

        client.send_json({"type": "move", "x": 0.25, "y": 0.75})
        client.send_json(
            {"type": "button", "x": 0.5, "y": 0.5, "button": 0, "action": "down"}
        )
        client.send_json(
            {"type": "button", "x": 0.5, "y": 0.5, "button": 0, "action": "up"}
        )
        client.send_json(
            {"type": "wheel", "x": 0.5, "y": 0.5, "delta": -120, "horizontal": False}
        )
        client.send_json({"type": "ping", "t": 1234})

        pong = None
        for _ in range(10):
            message = client.recv_json()
            if message.get("type") == "pong":
                pong = message
                break
        self.assertIsNotNone(pong)
        self.assertEqual(pong["t"], 1234)

        deadline = time.time() + 2
        while time.time() < deadline and len(self.controller.moves) < 4:
            time.sleep(0.01)
        self.assertIn((0.25, 0.75), self.controller.moves)
        self.assertIn((0, True), self.controller.buttons)
        self.assertIn((0, False), self.controller.buttons)
        self.assertIn((-120, False), self.controller.wheels)
        client.close()

    def test_pressed_button_is_released_when_client_disconnects(self):
        origin = f"http://127.0.0.1:{self.port}"
        client = WebSocketTestClient("127.0.0.1", self.port, origin=origin)
        client.recv_json()
        client.send_json(
            {"type": "button", "x": 0.5, "y": 0.5, "button": 2, "action": "down"}
        )
        deadline = time.time() + 2
        while time.time() < deadline and (2, True) not in self.controller.buttons:
            time.sleep(0.01)
        client.close()

        deadline = time.time() + 2
        while time.time() < deadline and (2, False) not in self.controller.buttons:
            time.sleep(0.01)
        self.assertIn((2, False), self.controller.buttons)


if __name__ == "__main__":
    unittest.main()
