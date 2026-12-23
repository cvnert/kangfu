"""Stateless journey transitions. Go owns identity, authorization and PostgreSQL state."""
from __future__ import annotations
import copy
import json
import logging
import uuid
from datetime import datetime, timezone
from pathlib import Path
from typing import Literal

from fastapi import APIRouter, HTTPException
from pydantic import BaseModel, ConfigDict, Field, model_validator
from .inquiry import respond
from .emotion import turn_options
from .interaction import interaction_context
from .llm import complete_json, model_budget

router = APIRouter(prefix='/v1/agent/journey')
STAGES = {'inquiry': '接诊问诊', 'assessment': '初次评定', 'reassessment': '阶段复评', 'complete': '实训复盘'}


class Strict(BaseModel):
    model_config = ConfigDict(extra='forbid', str_strip_whitespace=True)


class Performance(Strict):
    alone: str = Field(min_length=1, max_length=1500)
    assisted: str = Field(min_length=1, max_length=1500)


class Task(Strict):
    id: str = Field(pattern=r'^[a-z][a-z0-9_]{0,39}$')
    label: str = Field(min_length=1, max_length=80)
    condition: str = Field(min_length=1, max_length=1500)
    initial: Performance
    reassessment: Performance


class Patient(Strict):
    name: str = Field(min_length=1, max_length=80)
    age: int = Field(ge=0, le=120, strict=True)
    sex: Literal['男', '女'] = '男'
    personality: Literal['配合型', '焦虑型', '抵触型', '沉默型', '健谈型', '情绪低落型', '认知障碍模拟', '家属主导型'] = '焦虑型'


class Template(Strict):
    patient: Patient
    opening: str = Field(min_length=1, max_length=500)
    background: str = Field(min_length=1, max_length=6000)
    facts: list[str] = Field(min_length=1, max_length=30)
    reassessment_day: int = Field(ge=2, le=365, strict=True)
    tasks: list[Task] = Field(min_length=1, max_length=10)

    @model_validator(mode='after')
    def check(self):
        if len({t.id for t in self.tasks}) != len(self.tasks):
            raise ValueError('观察任务标识不能重复')
        if any(not f.strip() or len(f) > 2000 for f in self.facts):
            raise ValueError('固定事实不能为空，每项不超过2000字')
        return self


class Action(Strict):
    action: Literal['talk', 'rewind', 'cancel_rewrite', 'observe', 'advance']
    message: str = Field(default='', max_length=2000)
    turn_id: str = Field(default='', max_length=80)
    task: str = Field(default='', max_length=40)
    reason: str = Field(default='', max_length=1500)
    summary: str = Field(default='', max_length=3000)
    goal: str = Field(default='', max_length=3000)
    interpretation: str = Field(default='', max_length=3000)
    plan: str = Field(default='', max_length=3000)
    evidence_ids: list[str] = Field(default_factory=list, max_length=100)


def now():
    return datetime.now(timezone.utc).isoformat()


def key():
    return uuid.uuid4().hex


def required(value, label):
    if not value.strip():
        raise ValueError('请填写' + label)
    return value.strip()


def create(template, version):
    template = Template.model_validate(template).model_dump()
    emotion = turn_options(template['patient'], {})
    interaction = interaction_context(emotion, {}, [])
    interaction.pop('can_ask', None)
    interaction['pending'] = template['opening']
    return {'template': template, 'template_version': version, 'stage': 'inquiry', 'version': 0,
            'opening': template['opening'], 'turns': [], 'observations': [], 'decisions': [], 'notes': {},
            'branches': [], 'pending_rewrite': None, 'created_at': now(),
            'memory': {'interaction': interaction, 'emotion': emotion['previous']},
            'events': [{'type': 'created', 'stage': 'inquiry', 'at': now()}]}


def patient_case(state):
    template = state['template']
    phase = 'reassessment' if state['stage'] == 'reassessment' else 'initial'
    actions = {t['id']: {'label': t['label'], **t[phase]} for t in template['tasks']}
    # Only the active phase is delivered to the model. The complete template stays private.
    return {'patient': template['patient'], 'content': {'journey': True, 'summary': template['background'],
            'stage': state['stage'], 'simulated_day': template['reassessment_day'] if phase == 'reassessment' else 1,
            'facts': template['facts'], 'current_actions': actions, 'student_records': state['decisions'],
            'prior_observations': [o for o in state['observations'] if o['stage'] == 'assessment'] if phase == 'reassessment' else []}}


def decision(state, module, label, content, refs):
    state['decisions'].append({'id': key(), 'stage': state['stage'], 'module': module, 'label': label,
                              'content': content, 'evidence_ids': list(dict.fromkeys(refs)), 'at': now(), 'status': 'student_statement_unreviewed'})


def transition(original, action, responder=respond):
    state = copy.deepcopy(original)
    a = Action.model_validate(action)
    stage = state['stage']
    if stage == 'complete':
        raise ValueError('实训已经完成，请查看复盘')
    if a.action == 'talk':
        message = required(a.message, '对话内容')
        if len(state['turns']) >= 500:
            raise ValueError('本次对话已达500轮，请完成阶段记录')
        history = [{'role': 'patient', 'text': state['opening'], 'stage': 'inquiry', 'simulated_day': '1'}]
        for t in state['turns']:
            context = {'stage': t['stage'], 'simulated_day': str(state['template']['reassessment_day'] if t['stage'] == 'reassessment' else 1)}
            history += [{'role': 'student', 'text': t['message'], **context}, {'role': 'patient', 'text': t['reply'], **context}]
        prior = copy.deepcopy(state['memory'])
        result = responder(patient_case(state), history, message, prior)
        if not isinstance(result, dict) or not isinstance(result.get('reply'), str) or not isinstance(result.get('memory'), dict) or not isinstance(result.get('reaction'), dict):
            raise RuntimeError('患者回复格式异常，原记录已保留')
        # Keep an unanswered concern across stages until the student addresses it.
        # Ordinary single-session exercises retain their existing short cooldown.
        pending_concern = state['memory'].get('interaction', {}).get('pending', '')
        if pending_concern and result['reaction'].get('response') != '回应' and not result['memory'].get('interaction', {}).get('pending'):
            result['memory']['interaction']['pending'] = pending_concern
        turn = {**result, 'id': key(), 'message': message, 'stage': stage, 'at': now(), 'before_memory': state['memory']}
        pending = state['pending_rewrite']
        if pending:
            turn['replaces'] = pending['turns'][0]['id']
            state['branches'].append({'id': key(), 'at': now(), 'replaced_by': turn['id'], 'turns': pending['turns']})
            state['pending_rewrite'] = None
        state['turns'].append(turn)
        state['memory'] = result['memory']
    elif a.action == 'rewind':
        if state['pending_rewrite']:
            raise ValueError('请先完成或取消当前重练')
        index = next((i for i, t in enumerate(state['turns']) if t['id'] == a.turn_id and t['stage'] == stage), -1)
        if index < 0:
            raise ValueError('只可重练当前阶段的对话')
        state['pending_rewrite'] = {'turns': state['turns'][index:], 'memory': state['memory']}
        state['memory'] = state['turns'][index]['before_memory']
        state['turns'] = state['turns'][:index]
    elif a.action == 'cancel_rewrite':
        if state['pending_rewrite']:
            state['turns'] += state['pending_rewrite']['turns']
            state['memory'] = state['pending_rewrite']['memory']
            state['pending_rewrite'] = None
    else:
        if state['pending_rewrite']:
            raise ValueError('请先完成或取消当前重练')
        if a.action == 'observe':
            if stage not in ('assessment', 'reassessment'):
                raise ValueError('请先完成问诊记录')
            task = next((t for t in state['template']['tasks'] if t['id'] == a.task), None)
            if not task:
                raise ValueError('观察任务不存在')
            reason = required(a.reason, '任务选择理由')
            baseline = next((o for o in state['observations'] if o['stage'] == 'assessment' and o['task'] == a.task), None)
            if stage == 'reassessment' and not baseline:
                raise ValueError('复评只能选择本次初评已观察的任务')
            if any(o['stage'] == stage and o['task'] == a.task for o in state['observations']):
                return state
            performance = task['initial' if stage == 'assessment' else 'reassessment']
            state['observations'].append({'id': key(), 'task': task['id'], 'label': task['label'], 'condition': task['condition'],
                'alone': performance['alone'], 'assisted': performance['assisted'], 'stage': stage, 'reason': reason,
                'baseline_id': baseline['id'] if baseline else None, 'at': now(), 'source': '教师审核的模拟观察脚本'})
        elif stage == 'inquiry':
            valid = {t['id'] for t in state['turns'] if t['stage'] == stage}
            if not a.evidence_ids or not set(a.evidence_ids) <= valid:
                raise ValueError('请至少选择一条本阶段原话作为依据')
            note = {'summary': required(a.summary, '生活困难'), 'goal': required(a.goal, '患者目标'), 'evidence_ids': a.evidence_ids}
            decision(state, 'inquiry', '生活困难与本人目标', note, a.evidence_ids)
            state['notes'][stage] = note
            state['stage'] = 'assessment'
        else:
            observations = [o for o in state['observations'] if o['stage'] == stage]
            if not observations:
                raise ValueError('请先选择任务并记录模拟观察')
            if stage == 'reassessment' and {o['task'] for o in observations} != {o['task'] for o in state['observations'] if o['stage'] == 'assessment'}:
                raise ValueError('请完成全部初评任务的同条件复评')
            note = {'interpretation': required(a.interpretation, '评定解释'), 'plan': required(a.plan, '计划及理由')}
            refs = [o['id'] for o in observations] + [o['baseline_id'] for o in observations if o['baseline_id']]
            decision(state, 'assessment', '初评解释' if stage == 'assessment' else '复评对照与解释', {'text': note['interpretation']}, refs)
            decision(state, 'treatment', '初步计划' if stage == 'assessment' else '调整计划与理由', {'text': note['plan']}, refs)
            state['notes'][stage] = note
            state['stage'] = 'reassessment' if stage == 'assessment' else 'complete'
            if state['stage'] == 'complete':
                state['completed_at'] = now()
        if a.action == 'advance':
            state['events'].append({'type': 'stage_advanced', 'from': stage, 'stage': state['stage'], 'at': now()})
    state['version'] += 1
    state['updated_at'] = now()
    return state


def public(state):
    def turn(t):
        return {k: copy.deepcopy(v) for k, v in t.items() if k not in ('memory', 'before_memory')}
    out = {k: copy.deepcopy(v) for k, v in state.items() if k not in ('template', 'memory', 'turns', 'branches', 'pending_rewrite')}
    out.update(patient=state['template']['patient'], stage_name=STAGES[state['stage']],
               day=state['template']['reassessment_day'] if state['stage'] in ('reassessment', 'complete') else 1,
               tasks=[{'id': t['id'], 'label': t['label']} for t in state['template']['tasks']],
               turns=[turn(t) for t in state['turns']], relationship=copy.deepcopy(state['memory']['interaction']),
               emotion=copy.deepcopy(state['memory'].get('emotion', {'mood': '担忧', 'level': 1})),
               branches=[{**{k: v for k, v in b.items() if k != 'turns'}, 'turns': [turn(t) for t in b['turns']]} for b in state['branches']],
               pending_rewrite=turn(state['pending_rewrite']['turns'][0]) if state['pending_rewrite'] else None)
    out['capabilities'] = [{'module': m, 'label': label, 'score': None, 'status': '待教师复核' if any(d['module'] == m for d in state['decisions']) else '本次尚未开展',
                            'decision_ids': [d['id'] for d in state['decisions'] if d['module'] == m], 'count_in_formal_results': False}
                           for m, label in [('inquiry', '康复问诊'), ('assessment', '康复评定'), ('treatment', '康复治疗'), ('education', '康复宣教')]]
    return out


@router.post('/validate')
def validate(body: Template):
    return {'data': body.model_dump()}


@router.post('/example')
def example():
    return {'data': json.loads(Path(__file__).with_name('journey_example.json').read_text(encoding='utf8'))}


class Generate(Strict):
    case: dict
    source_text: str = Field(default='', max_length=6000)


@router.post('/generate')
def generate(body: Generate):
    try:
        with model_budget():
            prompt = (
                '生成供教师审核的虚构康复连续实训草稿。只输出符合schema的JSON。已提供病史不能改写或编造。'
                'background和facts只写患者从初次接诊起知道的固定病史、家庭支持和本人目标，不写各阶段的活动表现、复评日期、未来变化、审核提示或生成指令。'
                'opening为初次接诊患者的第一句担忧，不能预知未来。初评和复评能力分别只写在tasks.initial和tasks.reassessment中，复评日期只写reassessment_day。'
                '任务分别写独立及协助表现，明确是谁、哪只手做什么，保持同条件对照。未提供的未来变化作为待教师审核的教学假设，界面会单独提示，不混入患者固定事实。'
                '不编造未提供的病史、用药、量表或保证治愈。患者用生活语言，任务id用小写英文。'
            )
            verifier = (
                '检查教学草稿的阶段信息隔离。background、facts、opening从问诊开始就会提供给患者模型。'
                '检查这三个字段是否泄露复评日期、后续阶段活动表现或恢复结果，或混入审核提示和模型指令。'
                '既有病史、初次接诊时的困扰、本人希望和一般治疗目标允许。tasks.reassessment和reassessment_day专门保存未来脚本，不因它们存在而判错。'
                '只输出JSON {"valid":true,"issues":[]}。发现错误时valid=false，issues最多3条，每条指出具体字段和待修改内容，不输出推理。'
            )
            payload = {'schema': Template.model_json_schema(), 'case': body.case, 'source': body.source_text}
            for _ in range(2):
                value = Template.model_validate(complete_json(prompt, json.dumps(payload, ensure_ascii=False), initial_tokens=4000)).model_dump()
                check = complete_json(verifier, json.dumps(value, ensure_ascii=False), initial_tokens=2200)
                if check.get('valid') is True:
                    return {'data': value}
                issues = check.get('issues')
                if not isinstance(issues, list) or not all(isinstance(x, str) for x in issues):
                    break
                payload['correction'] = {'draft': value, 'issues': issues[:3]}
            raise ValueError('阶段资料未通过隔离核对')
    except (ValueError, RuntimeError):
        raise HTTPException(503, '连续实训草稿生成未完成，请重试并核对资料')


class Create(Strict):
    template: Template
    template_version: str


@router.post('/create')
def new_instance(body: Create):
    state = create(body.template.model_dump(), body.template_version)
    return {'data': {'state': state, 'view': public(state)}}


class Transition(Strict):
    state: dict
    command: Action


@router.post('/transition')
def update(body: Transition):
    try:
        with model_budget():
            state = transition(body.state, body.command.model_dump())
            return {'data': {'state': state, 'view': public(state)}}
    except ValueError as error:
        raise HTTPException(422, str(error)[:250])
    except RuntimeError as error:
        logging.getLogger(__name__).warning('journey_reply_failed type=%s', type(error).__name__)
        raise HTTPException(503, '患者回复未完成或未通过事实核对，原记录已保留，请重试')
