import unittest
from unittest.mock import patch
from app.scoring import generate_cases


class GenerationTests(unittest.TestCase):
    def case(self):
        fields = ("chief", "present", "past", "exam", "diagnosis", "assessment", "goalShort",
                  "goalLong", "education", "inquiryPoints", "referenceAnswer", "scoringPoints")
        content = dict.fromkeys(fields, "教学病例资料")
        content["educationQuestions"] = "患者：问题一？\n家属：问题二？\n患者：问题三？"
        return {"title": "骨折病例", "patient": {"name": "教学患者", "sex": "女", "age": 78, "occupation": "退休"},
                "content": content, "tags": ["骨折"]}

    def test_rejects_patient_prose_instead_of_persisting_unreadable_fields(self):
        with patch("app.generation.complete_json", return_value={"cases": [{"title": "骨折病例", "patient": "女，78岁，退休", "content": {}, "tags": []}]}):
            with self.assertRaises(RuntimeError):
                generate_cases({"rehab_type": "骨科", "disease": "骨折", "difficulty": "基础", "count": 1})

    def test_preserves_structured_patient_and_requires_complete_batch(self):
        sample = self.case()
        with patch("app.generation.complete_json", return_value={"cases": [sample]}):
            result = generate_cases({"count": 1, "personality": "焦虑型", "age": 78, "focus": "家属沟通"})[0]
            self.assertEqual(result["patient"], {**sample["patient"], "personality": "焦虑型"})
            self.assertEqual(result["content"]["focus"], "家属沟通")
            for body in ({"age": 75}, {"previous_titles": [sample["title"]]}):
                with self.assertRaises(RuntimeError):
                    generate_cases(body)
            with self.assertRaises(RuntimeError):
                generate_cases({"count": 2})

    def test_does_not_replace_invalid_model_output_with_template_data(self):
        with patch("app.generation.complete_json", return_value={"title": "格式错误"}):
            with self.assertRaises(RuntimeError):
                generate_cases({"rehab_type": "骨科", "disease": "骨折", "difficulty": "基础", "count": 1})
