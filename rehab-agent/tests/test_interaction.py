import json
import unittest
from unittest.mock import patch

from app.inquiry import respond


class InteractionTests(unittest.TestCase):
    def setUp(self):
        self.history = []
        self.memory = {}

    def turn(self, **changes):
        output = {"reply": "我穿衣要家人帮忙。", "guidance": {"feedback": "反馈"}, **changes}
        with patch("app.inquiry.complete_json", return_value=output) as model:
            result = respond({}, self.history, "问题", self.memory)
        self.context = json.loads(model.call_args.args[1])["interaction"]
        self.history.extend([{"role": "user", "text": "问题"}, {"role": "patient", "text": result["reply"]}])
        self.memory = result["memory"]
        return result

    def test_concern_is_spoken_once_and_can_be_addressed_later(self):
        question = "我能自己穿衣吗？"
        self.assertNotIn(question, self.turn(question=question)["reply"])
        result = self.turn(question=question, reply="我穿衣要家人帮忙。" + question)
        self.assertEqual(result["reply"].count(question), 1)
        self.assertEqual(result["reaction"]["question"], question)
        result = self.turn(question="另一个问题？", response="暂未回应")
        self.assertFalse(result["reaction"]["question"])
        self.assertEqual(self.context["pending"], question)
        result = self.turn(response="回应")
        self.assertEqual(result["reaction"]["concern"], question)
        self.assertFalse(self.memory["interaction"]["pending"])
        self.assertFalse(self.turn(question=question)["reaction"]["question"])
        self.assertTrue(self.turn(question="您为什么要问这个？")["reaction"]["question"])

    def test_states_move_independently_and_remain_bounded(self):
        result = self.turn(trust_delta=1, cooperation_delta=-1, signal="引发担忧")
        self.assertEqual(result["guidance"]["mood"], "担忧")
        self.assertEqual(result["guidance"]["trust"], 4)
        self.assertEqual(result["guidance"]["cooperation"], 3)
        for _ in range(5):
            result = self.turn(trust_delta=1, cooperation_delta=-1)
        self.assertEqual(result["reaction"]["trust"], 5)
        self.assertEqual(result["reaction"]["cooperation"], 1)
        self.assertEqual(self.context["trust"], 5)
        self.assertEqual(self.context["cooperation"], 1)
