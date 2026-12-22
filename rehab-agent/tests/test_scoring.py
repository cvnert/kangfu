import unittest
import json
from unittest.mock import patch

from app.scoring import DEFAULT_DIMS, evaluate


class ScoringTests(unittest.TestCase):
    def test_case_specific_weights_replace_only_information_dimension(self):
        response = self.result(10)
        response["infoPoints"] = [
            {"id":"custom_0","status":"covered","messageIndex":0,"evidence":"穿衣"},
            {"id":"custom_1","status":"missing"},
        ]
        items = [{"name":"穿衣","weight":3},{"name":"家庭支持","weight":1,"required":True}]
        with patch("app.scoring.complete_json", return_value=response):
            result = evaluate("inquiry", {"content":{"checklist":json.dumps(items)}},
                              {"messages":[{"role":"user","text":"您能穿衣吗？"}]})
        self.assertEqual(result["dimensions"][0]["score"],22.5)
        self.assertEqual(result["score"],52.5)
        self.assertIn("家庭支持",result["suggestions"][0])

    def result(self, value=0):
        return {"score": 99, "dimensions": [{"name": name, "score": value, "max": maximum, "evidence": "未询问相关内容"} for name, maximum in DEFAULT_DIMS["inquiry"]], "suggestions": ["询问发生时间"]}

    def test_rejects_invented_rubric_instead_of_saving_arbitrary_dimensions(self):
        response = {"score": 80, "dimensions": [{"name": "模型随意创建维度", "score": 80, "max": 100}], "suggestions": ["补充追问"]}
        with patch("app.scoring.complete_json", return_value=response):
            with self.assertRaises(RuntimeError):
                evaluate("inquiry", {}, {"messages": []})

    def test_zero_is_valid_and_total_is_calculated_from_dimensions(self):
        with patch("app.scoring.complete_json", return_value=self.result()):
            self.assertEqual(evaluate("inquiry", {}, {})["score"], 0)

    def test_rejects_nonfinite_and_out_of_range_scores(self):
        for value in (float("nan"), float("inf"), -1, 101):
            with self.subTest(value=value), patch("app.scoring.complete_json", return_value=self.result(value)):
                with self.assertRaises(RuntimeError):
                    evaluate("inquiry", {}, {})

    def test_uses_the_supplied_teacher_rubric(self):
        result = {"dimensions": [{"name": "自定义沟通", "score": 10, "max": 20}], "suggestions": ["主动确认患者诉求"]}
        with patch("app.scoring.complete_json", return_value=result):
            self.assertEqual(evaluate("inquiry", {}, {}, [{"name": "自定义沟通", "max": 20}])["score"], 50)

    def test_grading_receives_the_complete_transcript_not_the_conversation_summary(self):
        messages = [{"role": "user", "text": f"实际提问{i}"} for i in range(100)]
        with patch("app.scoring.complete_json", return_value=self.result()) as model:
            evaluate("inquiry", {}, {"messages": messages})
        actual = json.loads(model.call_args.args[1])["payload"]["messages"]
        self.assertEqual(actual, messages)

    def test_assessment_rows_are_identified_as_student_plan_not_missing_messages(self):
        payload = {"dimensions": [{"name": "活动", "rows": [{"name": "Barthel指数", "reason": "了解穿衣和如厕所需协助"}]}]}
        response = {"dimensions": [{"name": "项目", "score": 10, "max": 20}], "suggestions": ["补充安全安排"]}
        with patch("app.scoring.complete_json", return_value=response) as model:
            evaluate("assessment", {}, payload, [{"name": "项目", "max": 20}])
        self.assertEqual(json.loads(model.call_args.args[1])["payload"], payload)
        self.assertIn("评定方案", model.call_args.args[0])
        self.assertIn("rows[].reason", model.call_args.args[0])

    def test_education_grades_student_answers_not_patient_questions(self):
        payload = {"transcript": [{"role": "family", "question": "能停药吗", "answer": "请遵医嘱不要自行停药"}]}
        response = {"dimensions": [{"name": "沟通", "score": 10, "max": 20}], "suggestions": ["确认理解"]}
        with patch("app.scoring.complete_json", return_value=response) as model:
            evaluate("education", {}, payload, [{"name": "沟通", "max": 20}])
        self.assertEqual(json.loads(model.call_args.args[1])["payload"], payload)
        self.assertIn("answer 才是学生回答", model.call_args.args[0])

    def test_inquiry_grading_includes_validated_coverage_without_changing_the_total(self):
        response = self.result(10)
        response["infoPoints"] = [{"id": "past", "status": "covered", "messageIndex": 0, "evidence": "有没有高血压？"}]
        with patch("app.scoring.complete_json", return_value=response) as model:
            result = evaluate("inquiry", {}, {"messages": [{"role": "user", "text": "有没有高血压？"}]})
        self.assertEqual(result["score"], 40)
        self.assertEqual(result["coverage_version"], 1)
        self.assertTrue(next(p for p in result["infoPoints"] if p["id"] == "past")["hit"])
        self.assertIn("coverage_checklist", json.loads(model.call_args.args[1]))


if __name__ == "__main__":
    unittest.main()
