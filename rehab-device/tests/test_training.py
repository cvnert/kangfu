import unittest
import hashlib
from training import TrainingService
from platform_client import PlatformError


class PlatformFixture:
    def __init__(self):
        self.role = 'student'
        self.calls = []
        self.expired = False

    def request(self, method, path, data=None, token=''):
        self.calls.append((method, path, data, token))
        if self.expired:
            raise PlatformError(401, 'missing_token', '请先登录')
        if path == '/v1/auth/login':
            return {'access_token': 'private-upstream-token', 'user': {'role':self.role,'username':'qa','display_name':'测试学生'}}
        if path == '/v1/student/cases':
            return [{'id':'case1','title':'问诊病例','patient':{'name':'虚拟患者'},'content':{}}]
        if path == '/v1/student/assignments':
            return [{'id':'assignment1','case_id':'case1','title':'作业','status':'ongoing','deadline':None}]
        if path == '/v1/student/inquiry/sessions':
            return {'id':'session1','status':'active','started_at':'2026-11-27T00:00:00Z','messages':[]}
        if path == '/v1/student/inquiry/messages':
            return {'session_id':'session1','message':{'id':'reply1','role':'patient','text':'我用左手喝水。'},'guidance':{'feedback':'继续询问生活困难'}}
        if path == '/v1/submissions':
            return {'id':'submission1','score':80,'dimensions':[],'suggestions':['补充安全询问']}
        raise AssertionError(path)


class TrainingTests(unittest.TestCase):
    def setUp(self):
        self.remote = PlatformFixture()
        self.service = TrainingService(self.remote)

    def test_student_login_does_not_expose_upstream_token(self):
        result=self.service.login('qa','secret')
        self.assertEqual(result['user']['display_name'],'测试学生')
        self.assertNotIn('private-upstream-token',str(result))
        self.assertEqual(self.service.state(result['id'])['cases'][0]['id'],'case1')

    def test_teacher_cannot_start_student_training(self):
        self.remote.role='teacher'
        with self.assertRaises(PlatformError) as error: self.service.login('qa','secret')
        self.assertEqual(error.exception.status,403)

    def test_real_session_and_submission_use_server_owned_transcript(self):
        key=self.service.login('qa','secret')['id']
        state=self.service.start(key,'case1','assignment1')
        self.assertEqual(state['inquiry']['session_id'],'session1')
        reply=self.service.message(key,'您怎么喝水？','request_0001')
        self.assertEqual(reply['inquiry']['messages'][-1]['text'],'我用左手喝水。')
        report=self.service.submit(key)['inquiry']['result']
        self.assertEqual(report['score'],80)
        self.assertEqual(self.remote.calls[-1][2]['payload'],{'session_id':'session1'})
        self.assertEqual(self.remote.calls[-1][2]['assignment_id'],'assignment1')
        self.service.submit(key)
        self.assertEqual(sum(c[1]=='/v1/submissions' for c in self.remote.calls),1)

    def test_unknown_account_and_expired_session_are_rejected(self):
        with self.assertRaises(PlatformError): self.service.state('invented')
        key=self.service.login('qa','secret')['id']
        self.service.logout(key)
        with self.assertRaises(PlatformError): self.service.state(key)

    def test_failed_question_retains_identity_and_blocks_different_question(self):
        key=self.service.login('qa','secret')['id']
        self.service.start(key,'case1')
        original=self.remote.request
        failed=[True]
        def request(method,path,data=None,token=''):
            if path.endswith('/messages') and failed[0]:
                failed[0]=False
                raise PlatformError(503,'agent_unavailable','稍后重试')
            return original(method,path,data,token)
        self.remote.request=request
        with self.assertRaises(PlatformError): self.service.message(key,'喝水如何？','request_0001')
        self.assertEqual(self.service.state(key)['inquiry']['pending']['id'],'request_0001')
        with self.assertRaises(PlatformError): self.service.message(key,'穿衣如何？','request_0002')
        with self.assertRaises(PlatformError): self.service.submit(key)
        state=self.service.message(key,'喝水如何？','request_0001')
        self.assertEqual(len(state['inquiry']['messages']),2)
        self.service.message(key,'喝水如何？','request_0001')
        self.assertEqual(sum(c[1].endswith('/messages') for c in self.remote.calls),1)

    def test_upstream_expiry_invalidates_local_session(self):
        key=self.service.login('qa','secret')['id']; self.remote.expired=True
        with self.assertRaises(PlatformError): self.service.start(key,'case1')
        with self.assertRaises(PlatformError): self.service.state(key)

    def test_resume_pending_request_does_not_duplicate_saved_question(self):
        key=self.service.login('qa','secret')['id']
        digest=hashlib.sha256(b'session1:request_0001').hexdigest()
        original=self.remote.request
        def request(method,path,data=None,token=''):
            if path.endswith('/sessions/session1'):
                return {'id':'session1','case_id':'case1','status':'active','started_at':'2026-11-27T00:00:00Z','messages':[{'id':'msg_device_u_'+digest,'role':'user','text':'喝水如何？'}]}
            return original(method,path,data,token)
        self.remote.request=request
        state=self.service.resume(key,'session1',pending={'id':'request_0001','text':'喝水如何？'})
        self.assertEqual(state['inquiry']['pending']['id'],'request_0001')
        self.assertEqual(len(self.service.message(key,'喝水如何？','request_0001')['inquiry']['messages']),2)

    def test_malformed_error_response_is_safe(self):
        from platform_client import PlatformClient
        for raw in [b'[]',b'{"error":"private upstream error"}']:
            with self.assertRaises(PlatformError): PlatformClient._decode(502,raw)
