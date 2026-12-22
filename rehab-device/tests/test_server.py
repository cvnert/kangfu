import json
import threading
import unittest
import sys
from urllib.error import HTTPError
from urllib.request import Request, urlopen

from server import DebugServer
from speech import SpeechService


class HttpBoundaryTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.server = DebugServer(("127.0.0.1", 0))
        cls.thread = threading.Thread(target=cls.server.serve_forever, daemon=True)
        cls.thread.start()
        cls.base = f"http://127.0.0.1:{cls.server.server_port}"

    @classmethod
    def tearDownClass(cls):
        cls.server.shutdown()
        cls.server.server_close()
        cls.thread.join()

    def post(self, data, authenticated=True, path='/v1/commands'):
        headers = {"Content-Type": "application/json", "Origin": self.base}
        if authenticated:
            headers["X-Device-Token"] = self.server.csrf
        request = Request(self.base + path, data=json.dumps(data).encode(), headers=headers)
        try:
            response = urlopen(request, timeout=3)
        except HTTPError as error:
            response = error
        with response:
            return response.status, json.load(response)

    def test_requires_local_page_token(self):
        status, body = self.post({"type": "ping"}, False)
        self.assertEqual(status, 403)
        self.assertEqual(body["error"]["code"], "forbidden")

    def test_missing_device_is_not_empty_success(self):
        status, body = self.post({"type": "ping"})
        self.assertEqual(status, 409)
        self.assertEqual(body["error"]["code"], "not_connected")

    def test_rejects_unknown_commands(self):
        status, body = self.post({"type": "erase"})
        self.assertEqual(status, 400)
        self.assertEqual(body["error"]["code"], "invalid_request")

    def test_does_not_serve_arbitrary_files(self):
        with self.assertRaises(HTTPError) as caught:
            urlopen(self.base + "/../server.py", timeout=3)
        self.assertEqual(caught.exception.code, 404)

    def test_rejects_non_string_type_without_server_crash(self):
        status, body = self.post({"type": []})
        self.assertEqual(status, 400)
        self.assertEqual(body["error"]["code"], "invalid_request")

    def test_local_voice_start_does_not_require_a_board(self):
        service = SpeechService(command=[sys.executable, '-u', '-c', "import json; print(json.dumps({'type':'ready'}),flush=True); input(); print(json.dumps({'type':'done'}),flush=True)"])
        self.addCleanup(service.close)
        self.server.speech = service
        status, body = self.post({}, path='/v1/speech/start')
        self.assertEqual(status, 200)
        self.assertTrue(body['data']['active'])
        session_id = body['data']['id']
        status, _ = self.post({'id': session_id}, path='/v1/speech/stop')
        self.assertEqual(status, 200)

    def test_voice_capture_requires_page_token(self):
        status, body = self.post({}, authenticated=False, path='/v1/speech/start')
        self.assertEqual(status, 403)
        self.assertEqual(body['error']['code'], 'forbidden')

    def test_voice_does_not_accept_arbitrary_audio_paths(self):
        status, body = self.post({'wave':'C:/private.wav'}, path='/v1/speech/start')
        self.assertEqual(status, 400)
        self.assertEqual(body['error']['code'], 'invalid_request')

    def test_voice_rejects_unknown_and_invalid_sessions(self):
        status, _ = self.post({'id':[]}, path='/v1/speech/stop')
        self.assertEqual(status, 400)
        status, _ = self.post({'id':'stale-session'}, path='/v1/speech/poll')
        self.assertEqual(status, 404)
