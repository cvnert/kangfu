import unittest
from unittest.mock import patch

from fastapi import HTTPException

from app.education import EducationTurn, education


class EducationTest(unittest.TestCase):
    def setUp(self):
        self.turn = EducationTurn(
            case={"patient": {"personality": "焦虑型"}}, goals=["康复预期", "家中协助"],
            role="patient", question="能恢复吗？", message="先讨论近期目标", state={},
        )
        self.result = dict(reply="我想先练习喝水", teachBack=False, signal="支持",
                           trust=1, cooperation=0, understanding=1, changes=[])

    def run_turn(self, changes, **overrides):
        output = {**self.result, **overrides, "changes": changes}
        with patch("app.education.complete_json", return_value=output):
            return education(self.turn)["data"]["state"]

    def test_explanation_then_teachback_with_actual_quote(self):
        explanation = {"id": 1, "status": "explained", "quote": "近期目标"}
        confirmed = {"id": 1, "status": "confirmed", "quote": "先练习喝水"}
        self.turn.state = self.run_turn([explanation])
        self.assertEqual(self.turn.state["statuses"], ["explained", "untouched"])
        self.turn.message = "懂了吗？"
        self.assertEqual(self.run_turn([confirmed])["statuses"][0], "explained")
        self.turn.message = "用自己的话再说说看？"
        self.assertEqual(self.run_turn([{**confirmed, "quote": "未说过"}], teachBack=True)["statuses"][0], "explained")
        result = self.run_turn([confirmed, {**confirmed, "id": 2}], teachBack=True)
        self.assertEqual(result["statuses"], ["confirmed", "untouched"])

    def test_misunderstanding_can_be_corrected_and_checked_again(self):
        self.turn.state = {"statuses": ["confirmed", "untouched"]}
        self.turn.state = self.run_turn([{"id": 1, "status": "misunderstood", "quote": "马上就能好"}],
                                        reply="马上就能好吗？", signal="引发担忧")
        self.assertEqual(self.turn.state["statuses"][0], "misunderstood")
        self.assertEqual(self.turn.state["emotion"]["mood"], "焦虑")
        corrected = self.run_turn([{"id": 1, "status": "explained", "quote": "近期目标"}])
        self.assertEqual(corrected["statuses"][0], "explained")

    def test_family_independent_persona_and_limits(self):
        self.turn.role = "family"
        self.turn.state = {"trust": 5, "understanding": 1}
        state = self.run_turn([], signal="常规", understanding=-1)
        self.assertEqual((state["trust"], state["understanding"], state["emotion"]["mood"]), (5, 1, "平静"))

    def test_malformed_model_output_does_not_advance_practice(self):
        for change in [{"trust": 2}, {"signal": "x"}, {"reply": " "}, {"teachBack": 1}]:
            with self.assertRaises(HTTPException) as error:
                self.run_turn([], **change)
            self.assertEqual(error.exception.status_code, 503)
        with self.assertRaises(HTTPException):
            self.run_turn([{"id": 3, "status": "confirmed", "quote": "不存在"}])
