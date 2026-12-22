import copy
import unittest
from unittest.mock import patch

from app.context import prepare_history


class ContextTests(unittest.TestCase):
    def history(self, count=32):
        return [{"role": "user" if i % 2 == 0 else "patient", "text": "起病两周" if i == 0 else f"生活情况{i}"} for i in range(count)]

    def summary(self):
        return {"patient_facts": ["患者报告起病两周"], "student_topics": ["学生询问起病时间"], "pending": [], "uncertainties": []}

    def test_short_history_is_kept_without_an_extra_model_call(self):
        history = self.history(4)
        with patch("app.context.complete_json") as model:
            packed, memory = prepare_history(history, {})
        self.assertEqual(packed["recent_messages"], history)
        self.assertIsNone(packed["earlier_summary"])
        self.assertEqual(memory, {})
        model.assert_not_called()

    def test_old_turns_are_summarized_recent_turns_remain_and_memory_is_reused(self):
        history = self.history()
        before = copy.deepcopy(history)
        with patch("app.context.complete_json", return_value=self.summary()) as model:
            packed, memory = prepare_history(history, {})
            longer = history + [{"role": "user", "text": "现在最想改善什么？"}, {"role": "patient", "text": "喝水"}]
            reused, next_memory = prepare_history(longer, memory)
        self.assertEqual(model.call_count, 1)
        self.assertEqual(packed["earlier_summary"]["patient_facts"], ["患者报告起病两周"])
        self.assertEqual(packed["recent_messages"], history[-8:])
        self.assertEqual(reused["recent_messages"], longer[24:])
        self.assertEqual(next_memory, memory)
        self.assertEqual(history, before, "compression must not mutate stored/raw messages")

    def test_memory_is_invalidated_when_its_source_history_changes(self):
        history = self.history()
        with patch("app.context.complete_json", return_value=self.summary()) as model:
            _, memory = prepare_history(history, {})
            history[0]["text"] = "历史已修正"
            prepare_history(history, memory)
        self.assertEqual(model.call_count, 2)

    def test_character_budget_triggers_compression_even_with_few_turns(self):
        history = [{"role": "user", "text": "已有资料" * 400} for _ in range(12)]
        with patch("app.context.complete_json", return_value=self.summary()) as model:
            packed, memory = prepare_history(history, {})
        model.assert_called_once()
        self.assertLess(len(packed["recent_messages"]), len(history))
        self.assertGreater(memory["through"], 0)

    def test_bad_summary_is_not_saved_or_silently_replaced(self):
        with patch("app.context.complete_json", return_value={"patient_facts": "invalid"}):
            with self.assertRaisesRegex(RuntimeError, "整理"):
                prepare_history(self.history(), {})
