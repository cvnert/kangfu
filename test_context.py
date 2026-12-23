import unittest
from demo import local,start,intro
class TestFollowup(unittest.TestCase):
    def talk(self,*messages):
        h=[dict(role='patient',text=intro)]
        mem=start()['memory']
        for m in messages:
            a=local(m,h,mem)
            h.extend([dict(role='student',text=m),dict(role='patient',text=a['reply'])])
            mem=a['memory']
        return a
    def test_context(self):
        m='不用担心 张叔 在别人帮助下能办到吗'
        for first,expected in [('您左手怎么了','杯底'),('您穿衣服有什么困难','衣襟')]:
            result=self.talk(first,m)
            self.assertIn(expected,result['reply'])
            self.assertNotIn('没有识别',result['reaction']['reason'])
            self.assertNotEqual(result['reaction']['response'],'回应')
    def test_switch(self):
        self.assertIn('衣襟',self.talk('左手怎么样','别人帮忙穿衬衫能办到吗')['reply'])
        self.assertIn('左手拿不稳',self.talk('您左手怎么了','没人帮呢')['reply'])
        self.assertIn('外孙女',self.talk('您左手怎么了','家里谁帮您')['reply'])
        self.assertIn('杯底',self.talk('您左手怎么了','在家人协助下呢')['reply'])
    def test_emotion(self):
        self.assertEqual(self.talk('快点说别磨叽')['reaction']['mood'],'抵触')
        self.assertEqual(self.talk('您左手怎么了','不能保证，咱们先评估一下好吗？')['reaction']['response'],'回应')
