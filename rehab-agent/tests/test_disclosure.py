import json
import unittest
from unittest.mock import patch
from app.disclosure import prepare_case

class DisclosureTest(unittest.TestCase):
    def test_private_information(self):
        rules = [{"topic":"工作","owner":"patient","when":"trust","fact":"辞职"},
                 {"topic":"家庭","owner":"family","when":"specific","fact":"女儿来访"}]
        case = {"content":{"familyRole":"妻子","familyFacts":"陪同","disclosures":json.dumps(rules)}}
        def classify(system,data):
            topics = json.loads(data)["topics"]
            self.assertNotIn("女儿来访",data)
            return {"specific":list(topics),"asked":list(topics)}
        new,_,_ = prepare_case(case,"工作",[],{},3)
        self.assertEqual(new["content"],{"familyRole":"妻子"})
        with patch("app.disclosure.complete_json",side_effect=classify):
            new,_,seen=prepare_case(case,"工作",[],{},4)
            self.assertEqual(new["content"]["availableFacts"],["辞职"])
            new,role,_=prepare_case(case,"【问家属】家庭",[],{"unlocked":seen},5)
            self.assertEqual(role,"family")
            self.assertEqual(new["content"]["availableFacts"],["女儿来访"])
            new,_,_=prepare_case(case,"工作",[],{"unlocked":seen},2)
            self.assertEqual(new["content"]["availableFacts"],["辞职"])
