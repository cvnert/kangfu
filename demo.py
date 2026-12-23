import json,re,sys,webbrowser
from pathlib import Path
from http.server import BaseHTTPRequestHandler,ThreadingHTTPServer
from followup import followup,last_activity
from app.emotion import turn_options
from app.interaction import Interaction,interaction_context,evolve
from app.inquiry import respond
from app.llm import configured

intro='小同志，我这左手总不听使唤。回家以后，我是不是啥事都得靠闺女了？'
facts=[
('起病经过','起病|发病|多久|什么时候|何时|多长时间|开始|哪天|怎么回事|^怎么了','三周前突然左边手脚使不上劲，送到医院说是脑梗。'),
('手部功能','左手|手指|握|抓|端杯|拿东西|使不上|无力|哪只手|手怎么|手.*不便|手.*怎么|手.*能做|怎么个|不听使唤|症状|不舒服|哪里不适|现在感觉|您的手|最近如何|身体怎么样|哪里不方便|病情|身体如何|什么问题|今天怎么样|感觉怎么样|怎么样了|怎么不听|情况如何|活动怎么样','左手能抬起来，可是抓不牢。扶着杯子的时候手会慢慢松开。'),
('生活自理','穿衣|衣服|扣子|吃饭|生活|自理|洗漱|日常|哪些事|什么事|哪件事|哪些影响|做什么|哪些方面|困难|不方便|哪些地方|自己做|具体.*(事|表现)|如厕','吃饭能用右手。穿衬衫时左手拽不住衣襟，扣子得让闺女帮忙。'),
('家庭支持','家里|家人|女儿|闺女|照顾|谁帮|谁来|一起住|独居|陪护|家属','和闺女、外孙女住一块儿。闺女白天上班，早晨总得等我穿好衣服才走。'),
('安全经历','摔|跌|滑倒|差点|站稳|安全|走路|步行','上周急着起身去拿衣服，差点摔了，幸好闺女在旁边扶住我。'),
('本人目标','最想|希望|目标|心愿|愿望|想做|优先|想先|最希望|最重要|期待|想恢复|最在意','我想早上自己穿好衬衫。闺女上班就不用再等我了。'),
('情绪顾虑','担心什么|害怕什么|顾虑|担忧|心情|心里|烦恼|怕什么|压力|最怕|担心的|怎么想','我怕拖累闺女。她嘴上说没事，可我看见她偷偷跟单位请假。'),
('职业兴趣','工作|职业|爱好|喜欢|以前干|放映|电影','退休前我是放电影的，换片盘那叫一个利索。'),
('姓名年龄','多大|几岁|年龄|叫什么|名字|称呼|贵姓','张建国，六十二。叫我张叔就行。')]
case={'patient':{'name':'张建国','age':62,'gender':'男','personality':'焦虑型'},'content':{'summary':'脑梗后康复期。','history':' '.join(x[2] for x in facts)}}
def local(m,h,mem):
    opt=turn_options(case['patient'],mem)
    c=interaction_context(opt,mem,h)
    prior=opt['previous']
    seen=mem.get('seen',[])
    def test(p):return bool(re.search(p,m))
    apology=test('对不起|抱歉|不好意思|刚才.*(急|不对|不好|冒失)|我错了')
    empathy=test('理解|能体会|能感受|辛苦|不容易|难受吧|我知道您|我知道你|听起来|换做是我|看得出|能明白|你很担心|您很担心|我懂|心疼|我能想到')
    respect=test('愿意|方便说|可以吗|好吗|好不好|慢慢来|不着急|别急|慢慢说|按您的|不想说也|您决定|您觉得|可以聊|我会陪|一起看看')
    rush=test('快点|赶紧|别废话|别烦|别啰嗦|快说|赶快|闭嘴|磨叽|啰嗦|必须|听我的|别磨|别矫情|怎么这么|怎么那么|你到底|说了多少|不许|你烦|笨|没用|活该|不配合|别装|少废话|别问了|懒|别说了|你给我|废物|问你话|老头|真麻烦|别想那么多') and not apology
    scare=test('好不了|没救|废了|一辈子|永远都|再也不能|瘫一|残废|不练就|再不.*就') and not test('不是说|不代表|不能说|不意味着')
    uncertain=test('不能保证|不保证|没法保证|说不准|因人而异|不一定|还不能|无法保证|不好说|暂时.*(判断|确定)|要看|取决于|不能确定|很难说|不能承诺|无法确定|没法确定')
    guarantee=test('(肯定|一定|保证|绝对|包你|百分之百).{0,8}(能|会|恢复|好|行|没问题)|没问题的|完全可以恢复') and not uncertain
    follow=test('评估|评定|看看|了解|试试|试一试|观察|一起练|一起想|一步一步|先从|再看|和您一起|一起找|一起制定|先练|先做|想办法')
    answered=(uncertain and follow) or (follow and test('穿衣|衬衫|扣子|自理|帮忙|独立|生活|手能|手的|哪些事|自己|能做'))
    support=empathy or respect or apology or answered
    matches=[i for i,(_,p,_) in enumerate(facts) if test(p)]
    if 1 in matches and test('手怎么|手.*怎么回事|手.*情况|手.*哪里|手.*问题') and not test('多久|何时|什么时候'):matches=[1]
    if 5 in matches:matches=[5]
    elif 6 in matches:matches=[6]
    elif 4 in matches:matches=[4]
    elif 0 in matches:matches=[0]
    elif 2 in matches and not test('谁|家里'):matches=[2]
    elif 3 in matches and test('谁|一起住|照顾'):matches=[3]
    if (apology or answered or empathy) and not test('吗|呢|？|什么|哪些|哪儿|怎么样|如何|能否|说说|告诉|想了解|谁|多久|能不能|哪|具体|影响'):matches=[]
    if test('然后呢|再说说|举个例子|怎么帮|怎么个|能展开|能说具体|具体点|详细|比如呢|还有呢') and seen and not matches:
        matches=[{0:1,1:2,2:3,3:6,6:5,5:2}.get(seen[-1],1)]
    clarification=followup(m,h)
    if clarification:matches=[clarification[0]]
    comfort=test('不用担心|不必担心|不要担心|别担心|别怕|放心|不要怕')
    repeated=any(x['role']=='student' and x['text']==m for x in h[-6:])
    many=m.count('？')+m.count('?')>1
    signal='施压' if rush else '引发担忧' if scare else '支持' if support else '触及难处' if test('拖累|连累|失去工作|负担') else '常规'
    trust=-1 if rush or scare or guarantee else int(support and not repeated)
    coop=-1 if rush or many else int((respect or answered or apology) and not repeated and not guarantee)
    response='回应' if answered and not (rush or guarantee or scare) else '部分回应' if uncertain or follow else '暂未回应'
    state=opt['options'][signal]
    feedback='普通提问保持了当前关系。试着从患者刚说的细节继续追问。'
    if guarantee:feedback='没有依据就承诺结果，患者可能不再信任你。说清还需要了解什么。'
    elif rush:feedback='催促或责备让张叔感到被评判。可以先为语气道歉，再征求他的意见。'
    elif scare:feedback='武断预言让他更担忧。先了解具体困难，避免替他断定结局。'
    elif many:feedback='一次问了好几件事，张叔很难逐一回答。下次先问一件。'
    elif repeated:feedback='这句话刚才说过了。抓住他回答里的具体动作，再往下问。'
    elif apology:feedback='你承认了刚才的语气问题，给了患者重新开口的机会。'
    elif answered:feedback='你说明了下一步准备做什么，让患者知道担心的事会被认真对待。'
    elif support:feedback='你给了患者表达和选择的空间。留意他有没有提出具体疑问。'
    elif signal=='触及难处':feedback='谈到难处让他有些低落，这不一定是沟通失误。留一点时间听他讲。'
    signal_feedback=feedback
    topic=matches[0] if matches else None
    question=''
    if clarification:
        reply=clarification[1]
        if topic not in seen:seen=seen+[topic]
        if not (rush or scare or guarantee or repeated or many):
            feedback='你在追问具体动作需要多少帮助。可以再确认哪些步骤是他自己完成的。'
            if comfort and c['pending']:
                feedback='你安慰了张叔，也追问了他需要的帮助。关于能否恢复，可以说明还需要评估什么。'
    elif topic is not None:
        reply=facts[topic][2]
        if topic==1 and c['trust']>=4:reply+='昨天我怕杯子掉了，都没敢接闺女倒的水。'
        if topic==2 and c['cooperation']>=4:reply+='最难的是第一颗扣子。'
        if topic not in seen:seen=seen+[topic]
        if topic in [1,2,5,6] and not rush and not scare and not guarantee:
            question='那我这只手还能恢复到以前吗？' if topic in [1,2] else '我以后还能自己穿衣服吗？'
    elif answered:reply='好，先看看我自己能做到哪一步。我最想试试自己扣上衬衫扣子。'
    elif apology:reply='嗯，我刚才也有点急。咱们慢慢说吧。'
    elif uncertain:reply='那……得怎么才能知道呢？'
    elif empathy:reply='谢谢你能理解。其实我最怕的是让闺女天天请假。'
    elif test('你好|您好|早上好|张叔好|我是|在吗|哈喽|早安|你好啊|下午好|^张叔[！!。]*$'):reply='你好，叫我张叔就行。我就是有点发愁，回家可怎么办。'
    elif respect or follow:reply='行啊，你想先了解哪一件事？'
    elif comfort or test('没事|加油'):reply='我也想放心，可回家穿衣服还得麻烦闺女呀。';feedback='安慰还没有回答他担心的具体问题。可以询问穿衣时哪一步需要帮助。'
    elif test('谢谢|再见|先这样'):reply='好，谢谢你肯听我说这些。'
    else:
        focus={'cup':'拿杯子','shirt':'穿衬衫','hand':'左手的情况','walk':'起身走路','meal':'吃饭'}.get(last_activity(h))
        reply=('您是接着问我'+focus+'的事，还是说别的？') if focus else '您想了解我平时怎么过，还是想问我回家后最担心什么？'
        if any(x.get('text')==reply for x in h[-3:]):reply='这件事我不太确定。您想问的是哪个具体动作？'
        feedback='本地规则没有识别这句话，不代表你问错了。可以换一种具体问法。'
    if rush:reply='你别这么催我。'+(reply if matches else '我有点不想说了。')
    elif scare:reply='真有这么严重？我听得心里发慌。'+(reply if matches else '')
    elif guarantee:reply='你还没看我试过，怎么就这么肯定呢？';matches=[];seen=mem.get('seen',[])
    elif state['level']>=2 and matches:reply='唉，'+reply
    elif support and matches:reply='好，我跟你说。'+reply
    if rush or scare or guarantee:feedback=signal_feedback
    if c['pending'] and response!='回应' and '没有识别' not in feedback and not (comfort and clarification):feedback+=' 他刚才的反问还没有得到完整回应。'
    a=Interaction(trust_delta=trust,cooperation_delta=coop,reason=feedback,question=question,response=response)
    reply,rel,r=evolve(c,a,prior,state,reply,feedback)
    return dict(reply=reply,reaction=r,memory=dict(interaction=rel,emotion=state,seen=seen),guidance=dict(feedback=feedback),topics=[facts[i][0] for i in matches[:1]])
def start():
    return dict(reply=intro,memory=dict(interaction=dict(trust=3,cooperation=3,pending=intro.split('。')[-1],age=0,asked=[],cooldown=0)),mode='模型对话' if configured() else '本地规则试玩')
class API(BaseHTTPRequestHandler):
    def valid(self):
        host='127.0.0.1:18792'
        return self.headers.get('Host')==host and self.headers.get('Origin','http://'+host)=='http://'+host
    def send(self,v,mime='application/json'):
        if not isinstance(v,bytes):v=json.dumps(v,ensure_ascii=False).encode()
        self.send_response(200);self.send_header('Content-Type',mime);self.send_header('Cache-Control','no-store');self.end_headers();self.wfile.write(v)
    def do_GET(self):
        if not self.valid():return self.send_error(403)
        if self.path=='/start':return self.send(start())
        files={'/':('index.html','text/html; charset=utf-8'),'/faces.png':('faces.png','image/png'),'/ward.png':('ward.png','image/png')}
        if self.path not in files:return self.send_error(404)
        path,mime=files[self.path];self.send(Path(path).read_bytes(),mime)
    def do_POST(self):
        if not self.valid() or self.path!='/talk' or self.headers.get('Content-Type')!='application/json':return self.send_error(403)
        try:
            n=int(self.headers['Content-Length'])
            if not 0<n<500000:raise ValueError()
            body=json.loads(self.rfile.read(n))
            m=body['message'].strip()[:500];h=body['history'];mem=body['memory']
            if configured():
                out=respond(case,h,m,mem)
                out['topics']=[label for label,pat,_ in facts if re.search(pat,m)][:1]
            else:out=local(m,h,mem)
            self.send(out)
        except Exception:self.send_error(502)
if __name__=='__main__':
    url='http://127.0.0.1:18792/'
    try:server=ThreadingHTTPServer(('127.0.0.1',18792),API)
    except OSError:
        import urllib.request
        if json.load(urllib.request.urlopen(url+'start',timeout=2))['reply']==intro:webbrowser.open(url)
        sys.exit()
    if '--quiet' not in sys.argv:webbrowser.open(url)
    server.serve_forever()
