import json
import unittest
from types import SimpleNamespace
from unittest.mock import MagicMock, patch
from urllib.error import HTTPError

from app import llm


class ModelTests(unittest.TestCase):
    def setUp(self):
        self.config = patch.object(llm, "settings", SimpleNamespace(base_url="http://unit.invalid", api_key="test-secret", model="test", timeout=60))
        self.config.start()
        self.addCleanup(self.config.stop)

    def response(self, text, finish_reason="stop"):
        response = MagicMock()
        response.__enter__.return_value.read.return_value = json.dumps({"choices": [{"message": {"content": text}, "finish_reason": finish_reason}]}).encode()
        return response

    def test_parses_fenced_json(self):
        with patch.object(llm.request, "urlopen", return_value=self.response('```json\n{"score":0}\n```')):
            self.assertEqual(llm.complete_json("test", "test"), {"score": 0})

    def test_timeout_is_explicit_instead_of_silently_returning_none(self):
        with patch.object(llm.request, "urlopen", side_effect=TimeoutError):
            with self.assertRaisesRegex(llm.ModelError, "超时"):
                llm.complete_json("test", "test")

    def test_auth_failure_does_not_expose_provider_body_or_secret(self):
        with patch.object(llm.request, "urlopen", side_effect=HTTPError("http://unit.invalid", 401, "test-secret", {}, None)):
            with self.assertRaises(llm.ModelError) as captured:
                llm.complete_json("test", "test")
            self.assertNotIn("test-secret", str(captured.exception))

    def test_rejects_malformed_json(self):
        with patch.object(llm.request, "urlopen", return_value=self.response('{bad')):
            with self.assertRaises(llm.ModelError):
                llm.complete_json("test", "test")

    def test_truncated_output_is_regenerated_concisely_before_returning_an_error(self):
        with patch.object(llm.request, "urlopen", side_effect=[self.response('{"reply":"cut', "length"), self.response('{"reply":"简短完整的回复"}')]) as transport:
            self.assertEqual(llm.complete_json("test", "history"), {"reply": "简短完整的回复"})
        self.assertEqual(transport.call_count, 2)
        first = json.loads(transport.call_args_list[0].args[0].data)
        retry = json.loads(transport.call_args_list[1].args[0].data)
        self.assertGreater(retry["max_tokens"], first["max_tokens"])
        self.assertIn("精简", retry["messages"][0]["content"])
        self.assertNotIn('cut', retry["messages"][-1]["content"])

    def test_recovery_is_bounded_and_does_not_return_partial_json(self):
        with patch.object(llm.request, "urlopen", return_value=self.response('{"score":', "length")) as transport:
            with self.assertRaisesRegex(llm.ModelError, "精简"):
                llm.complete_json("test", "history")
        self.assertEqual(transport.call_count, 2)

    def test_summary_and_reply_calls_share_one_request_time_budget(self):
        with patch.object(llm.time, "monotonic", side_effect=[100, 100, 110]), patch.object(llm.request, "urlopen", return_value=self.response('{}')) as transport:
            with llm.model_budget(30):
                llm.complete_json("summarize", "history")
                llm.complete_json("respond", "summary and recent")
        self.assertEqual(transport.call_args_list[0].kwargs["timeout"], 30)
        self.assertEqual(transport.call_args_list[1].kwargs["timeout"], 20)

    def test_auth_errors_are_not_retried_as_output_length_errors(self):
        with patch.object(llm.request, "urlopen", side_effect=HTTPError("http://unit.invalid",401,"secret",{},None)) as transport:
            with self.assertRaises(llm.ModelError):
                llm.complete_json("test", "history")
        self.assertEqual(transport.call_count,1)
