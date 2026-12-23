import copy
import json
import unittest
from unittest.mock import patch
from pathlib import Path
from fastapi import HTTPException
from pydantic import ValidationError
from app.journey import create, transition, public, patient_case, Template, Generate, generate
from app.journey_prompt import model_case, grounded_result
from app.llm import ModelError


class JourneyTests(unittest.TestCase):
    def setUp(self):
        self.template = json.loads((Path(__file__).parents[1] / 'app/journey_example.json').read_text(encoding='utf8'))
        self.state = create(self.template, 'published-v1')
        self.calls = []

    def reply(self, case, history, message, memory):
        self.calls.append(copy.deepcopy((case, history, message, memory)))
        memory['interaction']['trust'] += 1
        return {'reply': '这里是确定性的测试回复。', 'memory': memory, 'reaction': {'mood': '平静'}, 'guidance': {}}

    def talk(self, message='扶杯子有人帮呢？'):
        self.state = transition(self.state, {'action':'talk','message':message}, self.reply)

    def enter_assessment(self):
        self.talk()
        self.state = transition(self.state, {'action':'advance','summary':'扣扣子需要帮助','goal':'自己穿衣','evidence_ids':[self.state['turns'][0]['id']]})

    def observe(self, task):
        self.state = transition(self.state, {'action':'observe','task':task,'reason':'核实本人目标所需的活动能力'})

    def advance(self):
        self.state = transition(self.state, {'action':'advance','interpretation':'依据观察比较独立与协助表现','plan':'分步训练并根据复评调整'})

    def test_phase_projection_hides_future_and_private_memory(self):
        secret = 'FUTURE_ONLY_SENTINEL'
        self.state['template']['tasks'][0]['reassessment']['alone'] = secret
        self.talk()
        self.assertNotIn(secret, json.dumps(self.calls, ensure_ascii=False))
        exposed = json.dumps(public(self.state), ensure_ascii=False)
        self.assertNotIn(secret, exposed)
        for field in ['before_memory', '"memory"', '"template"']:
            self.assertNotIn(field, exposed)

    def test_same_patient_three_phases_evidence_and_comparison(self):
        self.enter_assessment()
        tasks = [t['id'] for t in self.template['tasks']]
        for task in tasks: self.observe(task)
        self.advance()
        self.talk('现在扣扣子还是需要别人帮助吗？')
        case, history, _, memory = self.calls[-1]
        self.assertEqual(case['content']['simulated_day'], self.template['reassessment_day'])
        self.assertEqual(case['patient'], self.template['patient'])
        self.assertEqual(len(case['content']['prior_observations']), len(tasks))
        self.assertIn('扣扣子需要帮助', json.dumps(case,ensure_ascii=False))
        self.assertEqual(memory['interaction']['trust'], 4)
        self.assertEqual(history[1]['stage'], 'inquiry')
        for task in tasks: self.observe(task)
        self.advance()
        result = public(self.state)
        self.assertEqual(result['stage'], 'complete')
        self.assertEqual(len(result['decisions']), 5)
        self.assertTrue(all(o['baseline_id'] for o in result['observations'] if o['stage']=='reassessment'))
        self.assertTrue(all(c['score'] is None and not c['count_in_formal_results'] for c in result['capabilities']))
        self.assertEqual(result['capabilities'][-1]['decision_ids'], [])
        with self.assertRaises(ValueError): self.talk()

    def test_failed_call_does_not_mutate_saved_state(self):
        before = copy.deepcopy(self.state)
        def fail(case, history, message, memory):
            memory['interaction']['trust'] = 99
            raise ModelError('unavailable')
        with self.assertRaises(ModelError): transition(self.state, {'action':'talk','message':'你好'},fail)
        self.assertEqual(self.state,before)

    def test_rewrite_cancel_restore_and_branch_evidence(self):
        self.talk('第一句')
        first = copy.deepcopy(self.state)
        self.talk('第二句')
        original = copy.deepcopy(self.state)
        rewind = {'action':'rewind','turn_id':first['turns'][0]['id']}
        self.state = transition(self.state,rewind)
        self.assertEqual(self.state['memory']['interaction']['trust'],3)
        with self.assertRaises(ValueError): transition(self.state,{'action':'advance'})
        self.state = transition(self.state,{'action':'cancel_rewrite'})
        self.assertEqual(self.state['turns'],original['turns'])
        self.assertEqual(self.state['memory'],original['memory'])
        self.state = transition(self.state,rewind)
        self.talk('换个说法')
        self.assertEqual(len(self.state['branches'][0]['turns']),2)
        self.assertEqual(self.state['turns'][0]['replaces'],first['turns'][0]['id'])
        self.assertNotIn('before_memory',json.dumps(public(self.state)))

    def test_requires_real_evidence_and_observations(self):
        for command in [{'action':'advance','summary':'a','goal':'b','evidence_ids':['fake']},{'action':'observe','task':self.template['tasks'][0]['id'],'reason':'a'}]:
            with self.assertRaises(ValueError): transition(self.state,command)
        self.enter_assessment()
        with self.assertRaises(ValueError): self.advance()
        for task in self.template['tasks']: self.observe(task['id'])
        self.advance()
        self.observe(self.template['tasks'][0]['id'])
        with self.assertRaises(ValueError): self.advance()
        with self.assertRaises(ValueError): transition(self.state,{'action':'rewind','turn_id':self.state['turns'][0]['id']})

    def test_template_and_students_are_independent(self):
        other=create(self.template,'published-v1')
        self.template['tasks'][0]['initial']['alone']='changed draft'
        self.talk()
        self.assertEqual(other['turns'],[])
        self.assertNotEqual(self.state['template']['tasks'][0]['initial']['alone'],'changed draft')
        self.enter_assessment()
        task=self.template['tasks'][0]['id']
        self.observe(task)
        duplicate=transition(self.state,{'action':'observe','task':task,'reason':'again'})
        self.assertEqual(duplicate,self.state)

    def test_personality_and_generic_case_do_not_assume_left_hand(self):
        self.template['patient']['personality']='配合型'
        self.template['tasks']=[{'id':'walk','label':'走路','condition':'固定走廊','initial':{'alone':'走两步','assisted':'扶住可以走'},'reassessment':{'alone':'走三步','assisted':'扶住可以走'}}]
        state=create(self.template,'v2')
        self.assertEqual(public(state)['emotion']['mood'],'平静')
        self.assertEqual(public(state)['relationship']['cooperation'],4)
        projected=model_case(patient_case(state))
        self.assertEqual(projected['primary_activity']['label'],'走路')
        self.assertNotIn('hand_function',projected)

    def test_template_rejects_duplicate_tasks_and_unknown_fields(self):
        self.template['tasks'].append(copy.deepcopy(self.template['tasks'][0]))
        with self.assertRaises(ValidationError): Template.model_validate(self.template)
        with self.assertRaises(ValidationError): transition(self.state,{'action':'talk','message':'x','stage':'complete'},self.reply)

    def test_unanswered_concern_survives_old_cooldown(self):
        def responder(case,history,message,memory):
            memory['interaction']['pending']=''
            return {'reply':'patient reply','memory':memory,'reaction':{'response':'暂未回应'}}
        updated=transition(self.state,{'action':'talk','message':'next'},responder)
        self.assertEqual(updated['memory']['interaction']['pending'],self.template['opening'])
        def resolved(case,history,message,memory):
            memory['interaction']['pending']=''
            return {'reply':'patient reply','memory':memory,'reaction':{'response':'回应'}}
        updated=transition(updated,{'action':'talk','message':'answer concern'},resolved)
        self.assertEqual(updated['memory']['interaction']['pending'],'')

    def test_fact_verification_repairs_once_and_fails_closed(self):
        answers=iter([{'reply':'unsupported'},{'supported':False,'unsupported_claims':['incorrect fact']},{'reply':'supported'},{'supported':True}])
        seen=[]
        def complete(system,payload,**kwargs):
            seen.append(json.loads(payload));return next(answers)
        result=grounded_result(complete,'system',{'case':{'current_actions':{}},'conversation':[]})
        self.assertEqual(result['reply'],'supported')
        self.assertEqual(seen[2]['correction']['unsupported_claims'],['incorrect fact'])
        answers=iter([{'reply':'bad'},{'supported':False,'unsupported_claims':['bad']},{'reply':'bad'},{'supported':False,'unsupported_claims':['bad']}])
        with self.assertRaises(ModelError): grounded_result(complete,'system',{'case':{},'conversation':[]})

    def test_generated_draft_repairs_future_facts_before_teacher_preview(self):
        leaking = copy.deepcopy(self.template)
        leaking['facts'].append('复评第8天将能短暂扶住杯子')
        with patch('app.journey.complete_json', side_effect=[leaking, {'valid': False, 'issues': ['facts混入未来表现']}, self.template, {'valid': True}]) as model:
            value = generate(Generate(case={'patient': self.template['patient']}))['data']
        self.assertEqual(value, self.template)
        correction = json.loads(model.call_args_list[2].args[1])['correction']
        self.assertIn('facts混入未来表现', correction['issues'])
        state = create(value, 'generated-v1')
        self.assertNotIn('短暂扶住空杯', json.dumps(patient_case(state), ensure_ascii=False))

    def test_generated_draft_repeated_isolation_failure_is_not_returned(self):
        with patch('app.journey.complete_json', side_effect=[self.template, {'valid': False, 'issues': ['unsafe fixed facts']}] * 2):
            with self.assertRaises(HTTPException) as failure:
                generate(Generate(case={}))
        self.assertEqual(failure.exception.status_code, 503)


if __name__=='__main__': unittest.main()
