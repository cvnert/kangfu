import unittest
from unittest.mock import patch

from app.coverage import analyze, validate_points


class CoverageTests(unittest.TestCase):
    def test_covered_point_requires_a_quote_from_the_students_actual_question(self):
        payload = {"messages": [{"role": "user", "text": "您之前有高血压吗？"}, {"role": "patient", "text": "我想先自己喝水。"}]}
        points = validate_points([
            {"id": "past", "status": "covered", "messageIndex": 0, "evidence": "您之前有高血压吗？"},
            {"id": "goals", "status": "covered", "messageIndex": 1, "evidence": "我想先自己喝水。"},
            {"id": "swallow", "status": "covered", "messageIndex": 0, "evidence": "喝水呛咳吗"},
            {"id": "medications", "status": "missing", "reason": "未见用药相关提问"}
        ], payload)
        by_id = {p["id"]: p for p in points}
        self.assertTrue(by_id["past"]["hit"])
        self.assertEqual(by_id["past"]["evidence"], "您之前有高血压吗？")
        self.assertIsNone(by_id["goals"]["hit"])
        self.assertIsNone(by_id["swallow"]["hit"])
        self.assertFalse(by_id["medications"]["hit"])
        self.assertEqual(len(points), 12)
        self.assertIsNone(by_id["baseline"]["hit"])

    def test_history_analysis_receives_the_whole_transcript_and_returns_a_versioned_result(self):
        payload = {"messages": [{"role": "user", "text": "最希望先恢复什么？"}]}
        with patch("app.coverage.complete_json", return_value={"infoPoints": [{"id": "goals", "status": "covered", "messageIndex": 0, "evidence": "最希望先恢复什么？"}]}) as model:
            result = analyze({"title": "实际病例"}, payload)
        self.assertEqual(result["coverage_version"], 1)
        self.assertEqual(result["provider"], "model")
        self.assertEqual(len(result["infoPoints"]), 12)
        self.assertIn("最希望先恢复什么", model.call_args.args[1])


if __name__ == "__main__":
    unittest.main()
