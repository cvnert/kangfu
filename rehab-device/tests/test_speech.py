"""Local speech sessions must not depend on a browser recognizer or a board."""
import sys
import time
import unittest

from speech import SpeechService, SpeechError


class SpeechSessionTests(unittest.TestCase):
    def test_stopping_preserves_result_and_releases_capture(self):
        worker = "import json,sys; print(json.dumps({'type':'ready'}),flush=True); input(); print(json.dumps({'type':'result','text':'test speech'}),flush=True); print(json.dumps({'type':'done','reason':'stopped'}),flush=True)"
        service = SpeechService(command=[sys.executable, '-u', '-c', worker])
        self.addCleanup(service.close)
        first = service.start()
        self.assertTrue(first['id'])
        service.stop(first['id'])
        deadline = time.monotonic() + 3
        while time.monotonic() < deadline:
            result = service.poll(first['id'])
            if result['state'] in {'done', 'error'}:
                break
            time.sleep(0.02)
        self.assertEqual(result['state'], 'done')
        self.assertEqual(result['text'], 'test speech')
        self.assertFalse(result['active'])

    def make_service(self, **options):
        worker = "import json; print(json.dumps({'type':'ready'}),flush=True); input(); print(json.dumps({'type':'done','reason':'stopped'}),flush=True)"
        service = SpeechService(command=[sys.executable, '-u', '-c', worker], **options)
        self.addCleanup(service.close)
        return service

    def test_rejects_a_second_capture_and_stale_stop(self):
        service = self.make_service()
        session = service.start()
        with self.assertRaises(SpeechError) as busy:
            service.start()
        self.assertEqual(busy.exception.status, 409)
        with self.assertRaises(SpeechError) as missing:
            service.stop('not-this-session')
        self.assertEqual(missing.exception.status, 404)
        self.assertTrue(service.poll(session['id'])['active'])

    def test_closes_capture_when_page_stops_heartbeating(self):
        service = self.make_service(lease_seconds=0.1)
        session = service.start()
        time.sleep(0.5)
        self.assertFalse(service.poll(session['id'])['active'])

    def test_worker_failure_is_visible_and_allows_retry(self):
        service = SpeechService(command=[sys.executable, '-c', 'raise SystemExit(2)'])
        self.addCleanup(service.close)
        first = service.start()
        deadline = time.monotonic() + 3
        while time.monotonic() < deadline:
            result = service.poll(first['id'])
            if not result['active']:
                break
            time.sleep(0.02)
        self.assertEqual(result['state'], 'error')
        self.assertTrue(result['error'])
        self.assertNotEqual(service.start()['id'], first['id'])
