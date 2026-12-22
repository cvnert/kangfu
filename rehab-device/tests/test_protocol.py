import json
import unittest

from protocol import make_request, MAX_TEXT_BYTES


class ProtocolTests(unittest.TestCase):
    def test_chinese_and_newlines_survive_one_serial_frame(self):
        text = "你好，这是康复实训。\n右手活动情况怎么样？"
        wire = make_request("display", "test-1", text=text)
        self.assertEqual(wire.count(b"\n"), 1)
        self.assertEqual(json.loads(wire), {
            "v": 1, "id": "test-1", "type": "display", "text": text,
        })

    def test_display_rejects_empty_control_and_oversize_text(self):
        for value in ["", "  \n", None, "\u0000", "中" * (MAX_TEXT_BYTES // 3 + 1)]:
            with self.subTest(value=repr(value)[:20]), self.assertRaises(ValueError):
                make_request("display", "x", text=value)

    def test_rejects_unsupported_command_and_invalid_page(self):
        for kind, fields in [("erase", {}), ("page", {"page": -1}), ("page", {"page": True})]:
            with self.subTest(kind=kind), self.assertRaises(ValueError):
                make_request(kind, "x", **fields)

    def test_rejects_protocol_overrides_and_missing_payload(self):
        for fields in [{"v": 2}, {"id": "changed"}, {"text": "ok", "other": "x"}, {}]:
            with self.subTest(fields=fields), self.assertRaises(ValueError):
                make_request("display", "x", **fields)


if __name__ == "__main__":
    unittest.main()
