"""Context for the fictional bedside case, used only by local mode."""
import re

def activity(text):
    for pattern, name in [
        ('杯|喝水|端水','cup'),('衬衫|衣服|穿衣|衣襟|扣子|纽扣','shirt'),
        ('吃饭|进食|筷子|勺子','meal'),('走路|步行|起身|行走|下床','walk'),
        ('左手|抓握|握力','hand')]:
        if re.search(pattern,text):return name

def last_activity(history):
    for item in reversed(history):
        if item['role']!='patient':continue
        found=activity(item['text'])
        if found:return found

def followup(message,history):
    text=re.sub(r'[，。\s、？！,?!]','',message)
    target=activity(text) or last_activity(history)
    if not target:return
    assisted=re.search('帮忙|帮助|帮我|帮你|帮您|帮着|人帮|怎么帮|协助|辅助|搀扶|有人扶|人搭把手|搭把手|别人扶|旁人扶|人托着',text)
    alone=re.search('独立|自己|单独|一个人|没人帮|无人帮|不.{0,4}(帮|扶|协助)|靠自己',text)
    if re.search('哪些事|什么事|哪些地方|哪里需要|谁(来|能|会|在)?帮|家里有谁|谁照顾|谁来照顾',text):return
    if re.search('最想|希望|最担心|多久|什么时候|起病|发病',text):return
    if not (assisted or alone or re.search('能办到|能做到|能完成|能不能做|能行吗|做得到|办得到|行不行|能做吗|能吗|哪一步|怎么个|怎么帮|怎么拿|怎么扶|具体呢',text)):return
    if not activity(text) and re.search('爬楼|上楼|开车|洗澡|洗脸|上厕所|刷牙|做饭|骑车|写字|康复训练|运动',text):return
    # These are authored patient statements for this demo, never treatment predictions.
    supported=assisted and not alone
    if target=='hand' and not assisted:return
    if target=='hand':
        return 1,'您是问拿杯子，还是穿衣服？这两件事我需要帮忙的地方不一样。'
    if target=='cup':
        return 1,('闺女帮我托着杯底，我就能把杯子送到嘴边。她一松手，我这左手还是握不稳。' if supported else '单靠左手拿不稳，杯子会往下滑。闺女帮我托着杯底就行。')
    if target=='shirt':
        return 2,('闺女帮我拉住衣襟，我能用右手扣上几颗。最上面那颗还得她帮忙。' if supported else '自己能把袖子套上，可左手拽不住衣襟，扣子还得闺女帮我。')
    if target=='meal':
        return 2,'吃饭我用右手，自己能吃，不用闺女喂。'
    if target=='walk':
        return 4,'上回我起身差点摔倒，是闺女扶住了我。您问我能走多远，我还真说不准。'
