"""Per-login student training; upstream owns transcripts, context memory and grades."""
import copy
import hashlib
from datetime import datetime, timezone
import re
import secrets
import threading
import time
from urllib.parse import quote

from platform_client import PlatformClient, PlatformError


def text_value(value, label, maximum=2000, empty=False):
    if not isinstance(value,str) or len(value)>maximum or (not empty and not value.strip()):
        raise PlatformError(422,'invalid_request',label+'无效')
    return value.strip()


class TrainingService:
    def __init__(self, remote=None):
        self.remote = remote or PlatformClient()
        self.sessions = {}
        self.lock = threading.RLock()
        self.login_times = []

    def login(self, username, password):
        username=text_value(username,'账号',128)
        text_value(password,'密码',256)
        with self.lock:
            now=time.monotonic()
            self.login_times=[t for t in self.login_times if now-t<60]
            if len(self.login_times)>=10:
                raise PlatformError(429,'rate_limit','登录尝试较多，请稍后再试')
            self.login_times.append(now)
        data=self.remote.request('POST','/v1/auth/login',{'username':username,'password':password})
        if data.get('user',{}).get('role')!='student':
            raise PlatformError(403,'student_required','请使用学生账号进行设备问诊')
        session={'id':secrets.token_urlsafe(32),'token':data['access_token'],'user':data['user'],
                 'expires':time.monotonic()+8*3600,'lock':threading.Lock(),'inquiry':None}
        self._catalog(session)
        with self.lock:
            self.sessions={k:s for k,s in self.sessions.items() if s['expires']>time.monotonic()}
            if len(self.sessions)>=16:
                raise PlatformError(429,'too_many_sessions','本机登录会话较多，请先退出其他页面的账号')
            self.sessions[session['id']]=session
        return self._snapshot(session)

    def _catalog(self, s):
        s['cases']=self._request(s,'GET','/v1/student/cases')
        s['assignments']=self._request(s,'GET','/v1/student/assignments')

    def _request(self,s,method,path,data=None):
        try:
            return self.remote.request(method,path,data,s['token'])
        except PlatformError as error:
            if error.status==401 or error.code=='account_disabled':
                self.logout(s['id'])
            raise

    def _get(self,key):
        with self.lock:
            s=self.sessions.get(key) if isinstance(key,str) else None
            if not s or s['expires']<=time.monotonic():
                if s: self.sessions.pop(key,None)
                raise PlatformError(401,'login_required','请先登录学生账号；过期后可重新登录恢复本次问诊')
            return s

    def _snapshot(self,s):
        inquiry=copy.deepcopy(s['inquiry'])
        if inquiry:
            inquiry['message_count']=len(inquiry['messages'])
            inquiry['messages']=inquiry['messages'][-100:]
        return copy.deepcopy({'id':s['id'],'user':s['user'],'cases':s['cases'],
                              'assignments':s['assignments'],'inquiry':inquiry})

    def state(self,key):
        s=self._get(key)
        with s['lock']:
            return self._snapshot(s)

    def logout(self,key):
        with self.lock:
            self.sessions.pop(key,None)
        return {'logged_out':True}

    def _selection(self,s,case_id,assignment_id):
        case=next((c for c in s['cases'] if c['id']==case_id),None)
        if not case: raise PlatformError(422,'invalid_case','请选择已发布病例')
        if assignment_id:
            a=next((a for a in s['assignments'] if a['id']==assignment_id and a['case_id']==case_id),None)
            if not a or a['status']!='ongoing':
                raise PlatformError(422,'invalid_assignment','该作业不可提交或与病例不匹配')
            if a.get('deadline') and datetime.fromisoformat(a['deadline'].replace('Z','+00:00'))<datetime.now(timezone.utc):
                raise PlatformError(422,'assignment_expired','该作业已超过截止时间')
        return case

    def start(self,key,case_id,assignment_id=None):
        s=self._get(key)
        with s['lock']:
            if s['inquiry'] and not s['inquiry'].get('result'):
                raise PlatformError(409,'active_inquiry','请先完成或保留当前问诊，不要重复开始')
            case=self._selection(s,case_id,assignment_id)
            data=self._request(s,'POST','/v1/student/inquiry/sessions',{'case_id':case_id})
            s['inquiry']={'session_id':data['id'],'case_id':case_id,'case_title':case['title'],
                          'assignment_id':assignment_id,'started_at':data['started_at'],'status':'active',
                          'messages':[],'guidance':{},'pending':None,'result':None}
            return self._snapshot(s)

    def resume(self,key,session_id,assignment_id=None,pending=None):
        s=self._get(key); session_id=text_value(session_id,'问诊会话',128)
        if pending is not None:
            if not isinstance(pending,dict) or set(pending)!={'id','text'} or not isinstance(pending['id'],str) or not re.fullmatch(r'[A-Za-z0-9_-]{8,64}',pending['id']):
                raise PlatformError(422,'invalid_request','待恢复问题无效')
            pending={'id':pending['id'],'text':text_value(pending['text'],'待恢复问题')}
        with s['lock']:
            data=self._request(s,'GET','/v1/student/inquiry/sessions/'+quote(session_id,safe=''))
            case=next((c for c in s['cases'] if c['id']==data['case_id']),{})
            s['inquiry']={'session_id':data['id'],'case_id':data['case_id'],'case_title':case.get('title','已保存问诊'),
                          'assignment_id':assignment_id,'started_at':data['started_at'],'status':data['status'],
                          'messages':data['messages'],'guidance':data.get('guidance') or {},'pending':None,'result':None}
            if pending and data['status']=='active':
                digest=hashlib.sha256((session_id+':'+pending['id']).encode()).hexdigest()
                saved=next((m for m in data['messages'] if m.get('id')=='msg_device_u_'+digest),None)
                replied=any(m.get('id')=='msg_device_p_'+digest for m in data['messages'])
                if saved and saved['text']!=pending['text']:
                    raise PlatformError(409,'request_conflict','恢复的问题与已保存记录不一致')
                if not replied: s['inquiry']['pending']=pending
            if data['status']=='ended':
                records=self._request(s,'GET','/v1/student/submissions')
                s['inquiry']['result']=next((r for r in records if r.get('payload',{}).get('session_id')==session_id),None)
            return self._snapshot(s)

    def _inquiry(self,s):
        inquiry=s['inquiry']
        if not inquiry: raise PlatformError(409,'no_inquiry','请先选择病例并开始问诊')
        return inquiry

    def message(self,key,message,request_id):
        message=text_value(message,'问题')
        if not isinstance(request_id,str) or not re.fullmatch(r'[A-Za-z0-9_-]{8,64}',request_id):
            raise PlatformError(422,'invalid_request','问题请求标识无效')
        s=self._get(key)
        if not s['lock'].acquire(False):
            raise PlatformError(409,'busy','上一项操作仍在处理，请稍候')
        try:
            i=self._inquiry(s)
            if i['status']!='active': raise PlatformError(409,'inquiry_ended','本次问诊已结束')
            if i.get('last_request')==request_id:
                if i.get('last_question')!=message: raise PlatformError(409,'request_conflict','同一请求不能修改问题')
                return self._snapshot(s)
            pending=i['pending']
            if pending and (pending['id']!=request_id or pending['text']!=message):
                raise PlatformError(409,'pending_question','请先重试上一问题，避免遗漏或重复记录')
            i['pending']={'id':request_id,'text':message}
            data=self._request(s,'POST','/v1/student/inquiry/messages',{'case_id':i['case_id'],
                'session_id':i['session_id'],'message':message,'request_id':request_id})
            user_id='msg_device_u_'+hashlib.sha256((i['session_id']+':'+request_id).encode()).hexdigest()
            if not any(m.get('id')==user_id for m in i['messages']):
                i['messages'].append({'id':user_id,'role':'user','text':message})
            i['messages'].append(data['message'])
            i['guidance']=data.get('guidance') or {}
            i['pending']=None; i['last_request']=request_id; i['last_question']=message
            return self._snapshot(s)
        finally:
            s['lock'].release()

    def submit(self,key):
        s=self._get(key)
        if not s['lock'].acquire(False): raise PlatformError(409,'busy','问诊仍在处理，请稍候')
        try:
            i=self._inquiry(s)
            if i['result']: return self._snapshot(s)
            if not i['messages'] or i['pending']:
                raise PlatformError(409,'incomplete_inquiry','请先完成当前问题并取得患者回复')
            start=datetime.fromisoformat(i['started_at'].replace('Z','+00:00'))
            elapsed=max(0,int((datetime.now(timezone.utc)-start).total_seconds()))
            result=self._request(s,'POST','/v1/submissions',{'case_id':i['case_id'],'assignment_id':i['assignment_id'],
                   'module':'inquiry','elapsed_seconds':elapsed,'payload':{'session_id':i['session_id']}})
            i['result']=result; i['status']='ended'
            return self._snapshot(s)
        finally:
            s['lock'].release()
