from platform_client import PlatformError
from training import text_value


def training_request(handler, payload):
    operation=handler.path.removeprefix('/v1/training/')
    fields={'login':{'username','password'},'state':set(),'logout':set(),
            'start':{'case_id','assignment_id'},'resume':{'session_id','assignment_id'},
            'message':{'message','request_id'},'submit':set()}
    if operation not in fields:
        raise PlatformError(404,'not_found','训练操作不存在')
    supplied=set(payload)-({'pending'} if operation=='resume' else set())
    if supplied!=fields[operation]:
        raise PlatformError(422,'invalid_request','请求字段无效')
    service=handler.server.training
    if operation=='login':
        result=service.login(payload['username'],payload['password'])
    else:
        key=text_value(handler.headers.get('X-Training-Session',''),'登录会话',128,empty=True)
        service._get(key)
        if operation in {'state','logout','submit'}:
            result=getattr(service,operation)(key)
        elif operation in {'start','resume'}:
            identity=text_value(payload['case_id' if operation=='start' else 'session_id'],'病例或会话',128)
            assignment=payload['assignment_id']
            if assignment is not None: assignment=text_value(assignment,'作业',128)
            result=service.resume(key,identity,assignment,payload.get('pending')) if operation=='resume' else service.start(key,identity,assignment)
        else:
            result=service.message(key,payload['message'],payload['request_id'])
    handler.send(200,{'data':result})
