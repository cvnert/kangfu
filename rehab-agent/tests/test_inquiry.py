import json
import unittest
from unittest.mock import patch

from app.inquiry import respond


class InquiryTests(unittest.TestCase):
    def test_emotion_survives_summary_and_repair_takes_multiple_turns(self):
        case = {"patient": {"personality": "焦虑型"}}
        memory = {}
        history = [{"role": "user", "text": "之前的问题"}] * 26
        summary = dict(patient_facts=[], student_topics=[], pending=[], uncertainties=[])
        for signal, expected in (("施压", "抵触"), ("常规", "抵触"), ("支持", "稍有缓和"), ("支持", "平静")):
            data = {"signal": signal, "reply": "患者回答", "guidance": {"feedback": "沟通反馈"}}
            with patch("app.inquiry.complete_json", return_value=data) as model, patch("app.context.complete_json", return_value=summary):
                result = respond(case, history, "问题", memory)
                sent = json.loads(model.call_args.args[1])
                self.assertEqual(sent["emotion"]["previous"]["mood"], memory.get("emotion", {}).get("mood", "担忧"))
                self.assertEqual(result["guidance"]["mood"], expected)
                memory = result["memory"]
                self.assertEqual(memory["summary"], summary)
                history.extend([{"role": "patient", "text": "回答"}] * 25)

    def test_legacy_case_and_fresh_inquiry_start_calm(self):
        with patch("app.inquiry.complete_json", return_value={"reply": "您好", "guidance": {"feedback": "开场"}}):
            self.assertEqual(respond({"patient": "旧病例"}, [], "您好")["guidance"]["mood"], "平静")

    def test_patient_reply_and_teaching_guidance_are_separate(self):
        data = {"reply": "右边手脚不方便，已经两周了。", "guidance": {"feedback": "已问到起病时间，可继续了解生活影响。", "next_questions": ["吃饭需要帮助吗？"], "missing_case_data": ["生活自理能力"]}}
        with patch("app.inquiry.complete_json", return_value=data):
            result = respond({"content": {"chief": "右侧活动不利2周"}}, [], "哪里不舒服？")
        self.assertEqual(result["reply"], data["reply"])
        self.assertEqual(result["guidance"]["missing_case_data"], ["生活自理能力"])

    def test_incomplete_guidance_is_an_error_not_a_fake_reply(self):
        with patch("app.inquiry.complete_json", return_value={"reply": "不知道"}):
            with self.assertRaises(RuntimeError):
                respond({}, [], "哪里不舒服？")

    def test_missing_data_is_limited_to_three_actionable_items(self):
        data = {"reply": "右侧活动不利。", "guidance": {"feedback": "继续了解生活影响。", "next_questions": ["吃饭需要帮助吗？"], "missing_case_data": ["进食", "穿衣", "如厕", "移动"]}}
        with patch("app.inquiry.complete_json", return_value=data):
            result = respond({}, [], "有什么困难？")
        self.assertEqual(result["guidance"]["missing_case_data"], ["进食", "穿衣", "如厕"])

    def test_guidance_can_stop_when_case_has_no_answerable_followups(self):
        data = {"reply": "具体情况暂时说不清。", "guidance": {"feedback": "病例资料不足，请联系教师补充。", "next_questions": [], "missing_case_data": ["生活自理情况"]}}
        with patch("app.inquiry.complete_json", return_value=data):
            result = respond({}, [], "能自己喝水吗？")
        self.assertEqual(result["guidance"]["next_questions"], [])
