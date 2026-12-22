import json
import unittest
from unittest.mock import patch

from app.llm import ModelError
from app.training import generate_question


class TrainingTests(unittest.TestCase):
    def question(self):
        return {
            "stem": "家属说患者在家活动少。哪条追问最能了解患者的康复期望？",
            "options": ["询问希望重新完成的日常活动", "记录住址", "询问天气", "核对就诊日期"],
            "answer_index": 0,
            "explanation": "患者希望恢复的日常活动能帮助明确具有个人意义的康复目标。",
        }

    def test_returns_a_model_question_targeted_to_the_selected_topic(self):
        sample = self.question()
        with patch("app.training.complete_json", return_value=sample) as complete:
            self.assertEqual(generate_question("inquiry", "康复期望与目标", ""), sample)
        prompt, payload = complete.call_args.args
        self.assertEqual(json.loads(payload)["topic"], "康复期望与目标")
        self.assertIn("虚拟", prompt)

    def test_rejects_duplicate_choices_or_invalid_answers(self):
        for changes in (
            {"options": ["同一选项"] * 4},
            {"answer_index": 4},
            {"answer_index": True},
            {"explanation": " "},
        ):
            with self.subTest(changes=changes):
                with patch("app.training.complete_json", return_value=self.question() | changes):
                    with self.assertRaises(ModelError):
                        generate_question("inquiry", "", "")

    def test_rejects_the_previous_question(self):
        sample = self.question()
        with patch("app.training.complete_json", return_value=sample):
            with self.assertRaises(ModelError):
                generate_question("inquiry", "康复期望与目标", sample["stem"])
