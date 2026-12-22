"""Small verified HTTPS client; no provider keys or credentials on the board."""
import http.client
import json
import os
from pathlib import Path
import ssl
from urllib.parse import urlsplit


class PlatformError(Exception):
    def __init__(self, status, code, message):
        super().__init__(message)
        self.status, self.code = status, code


class PlatformClient:
    def __init__(self, base=None, ca_file=None):
        self.base = (base or os.getenv('REHAB_DEVICE_API_URL', 'https://101.35.131.94')).rstrip('/')
        self.url = urlsplit(self.base)
        if self.url.scheme not in {'http', 'https'} or self.url.username or self.url.query or self.url.fragment or self.url.path:
            raise ValueError('Platform URL must be an origin')
        if self.url.scheme != 'https' and self.url.hostname not in {'127.0.0.1', 'localhost'}:
            raise ValueError('Remote platform requires verified HTTPS')
        self.ca_file = ca_file or os.getenv('REHAB_DEVICE_CA_FILE')
        bundled = Path(__file__).parent/'certs'/'platform.pem'
        if not self.ca_file and self.url.hostname == '101.35.131.94' and bundled.is_file():
            self.ca_file = str(bundled)

    def request(self, method, path, data=None, token=''):
        if not path.startswith('/v1/') or '..' in path:
            raise ValueError('Invalid platform resource')
        headers = {'Accept':'application/json'}
        if token:
            headers['Authorization'] = 'Bearer '+token
        raw = None
        if data is not None:
            headers['Content-Type'] = 'application/json'
            raw = json.dumps(data, ensure_ascii=False).encode('utf-8')
        connection = None
        try:
            if self.url.scheme == 'https':
                context = ssl.create_default_context(cafile=self.ca_file)
                connection = http.client.HTTPSConnection(self.url.hostname, self.url.port, timeout=10, context=context)
            else:
                connection = http.client.HTTPConnection(self.url.hostname, self.url.port, timeout=10)
            connection.connect()
            connection.sock.settimeout(100)
            connection.request(method, path, raw, headers)
            response = connection.getresponse()
            body = response.read(2*1024*1024+1)
            if len(body)>2*1024*1024:
                raise PlatformError(502,'invalid_response','平台返回内容过长，请稍后重试')
            return self._decode(response.status, body)
        except ssl.SSLError:
            raise PlatformError(503,'tls_error','无法验证平台安全连接，请检查服务证书配置') from None
        except (OSError, http.client.HTTPException):
            raise PlatformError(503,'platform_unavailable','平台连接中断或超时。已有问诊已保留，请重试同一问题或评分') from None
        finally:
            if connection:
                connection.close()

    @staticmethod
    def _decode(status, raw):
        try:
            result = json.loads(raw)
        except (ValueError, UnicodeDecodeError):
            raise PlatformError(502,'invalid_response','平台未返回有效数据，请稍后重试') from None
        if not isinstance(result,dict):
            raise PlatformError(502,'invalid_response','平台返回格式异常')
        if status >= 300:
            error=result.get('error') or {}
            if not isinstance(error,dict): error={}
            code=error.get('code','platform_error')
            if not isinstance(code,str): code='platform_error'
            safe={'invalid_credentials':'账号或密码错误','missing_token':'登录已过期，请重新登录',
                  'account_disabled':'账号已停用，请联系教师','not_found':'记录不存在或已下架',
                  'inquiry_ended':'该问诊已结束，请开始新的问诊','assignment_expired':'作业已超过截止时间',
                  'assignment_closed':'该作业已结束','inquiry_busy':'上一轮仍在处理，请稍后重试',
                  'request_conflict':'这次重试的问题与原问题不同，请恢复原问题或开始新一轮',
                  'forbidden':'当前账号没有该操作的权限'}
            message=safe.get(code,'平台暂时无法完成操作，已有记录保留，请稍后重试')
            raise PlatformError(status if 400<=status<=599 else 502,code,message)
        if 'data' not in result:
            raise PlatformError(502,'invalid_response','平台返回格式异常')
        return result['data']
