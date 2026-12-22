import io
import json
import unittest

from transport import BoardConnection, DeviceError


class FakePort:
    def __init__(self, response):
        self.response = response
        self.received = None
        self.input = io.BytesIO()
        self.is_open = True

    def write(self, wire):
        self.received = json.loads(wire)
        reply = {"v": 1, "id": self.received["id"], **self.response}
        self.input = io.BytesIO(b"boot log\n" + json.dumps(reply).encode() + b"\n")
        return len(wire)

    def flush(self):
        pass

    def readline(self, size):
        return self.input.readline(size)

    def close(self):
        self.is_open = False


class TransportTests(unittest.TestCase):
    def test_returns_matching_board_ack_and_skips_boot_logs(self):
        port = FakePort({"ok": True, "display_ready": True, "page": 0, "pages": 1})
        board = BoardConnection(port)
        result = board.command("ping")
        self.assertTrue(result["ok"])
        self.assertEqual(port.received["type"], "ping")

    def test_device_error_is_not_reported_as_success(self):
        board = BoardConnection(FakePort({"ok": False, "error": {"code": "invalid_page"}}))
        with self.assertRaisesRegex(DeviceError, "invalid_page"):
            board.command("page", page=99)

    def test_disconnect_is_clear(self):
        board = BoardConnection(FakePort({}))
        board.close()
        with self.assertRaises(DeviceError):
            board.command("ping")

    def test_truncated_text_ack_fails_integrity_check(self):
        board = BoardConnection(FakePort({"ok": True, "text_bytes": 1, "text_hash": 0}))
        with self.assertRaisesRegex(DeviceError, "校验"):
            board.command("display", text="中文不能丢失")


if __name__ == "__main__":
    unittest.main()
