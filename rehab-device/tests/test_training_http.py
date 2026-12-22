import json
import threading
import unittest
from urllib.error import HTTPError
from urllib.request import Request, urlopen

from server import DebugServer
from training import TrainingService
from test_training import PlatformFixture


class TrainingHttpTests(unittest.TestCase):
    def setUp(self):
        self.server=DebugServer(('127.0.0.1',0))
        self.server.training=TrainingService(PlatformFixture())
        self.thread=threading.Thread(target=self.server.serve_forever,daemon=True); self.thread.start()
        self.base=f'http://127.0.0.1:{self.server.server_port}'
        self.key=''

    def tearDown(self):
        self.server.shutdown(); self.server.server_close(); self.thread.join()

    def post(self,operation,data,csrf=True):
        headers={'Origin':self.base,'Content-Type':'application/json','X-Training-Session':self.key}
        if csrf: headers['X-Device-Token']=self.server.csrf
        request=Request(self.base+'/v1/training/'+operation,data=json.dumps(data).encode(),headers=headers)
        try: response=urlopen(request,timeout=3)
        except HTTPError as e: response=e
        with response: return response.status,json.load(response)

    def test_login_start_question_and_grade(self):
        status,result=self.post('login',{'username':'qa','password':'test'})
        self.assertEqual(status,200)
        self.key=result['data']['id']
        self.assertEqual(self.post('start',{'case_id':'case1','assignment_id':None})[0],200)
        self.assertEqual(self.post('message',{'message':'你好','request_id':'request_test_0001'})[0],200)
        status,result=self.post('submit',{})
        self.assertEqual(status,200); self.assertEqual(result['data']['inquiry']['result']['score'],80)

    def test_rejects_csrf_unknown_auth_and_unexpected_fields(self):
        self.assertEqual(self.post('login',{'username':'qa','password':'test'},False)[0],403)
        self.assertEqual(self.post('state',{})[0],401)
        self.assertEqual(self.post('login',{'username':'qa','password':'test','url':'http://evil'})[0],422)
