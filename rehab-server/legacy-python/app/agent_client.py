import json
from urllib import request

from .config import settings


def evaluate(payload: dict) -> dict:
    body = json.dumps(payload, ensure_ascii=False).encode()
    req = request.Request(f"{settings.agent_url.rstrip('/')}/v1/agent/evaluate", data=body, headers={"Content-Type": "application/json"}, method="POST")
    try:
        with request.urlopen(req, timeout=8) as response:
            return json.loads(response.read().decode())
    except Exception:
        return {"data": {"score": 70, "dimensions": [], "suggestions": ["Agent 服务暂不可用，已使用服务端兜底评分。"], "provider": "server-fallback"}}


def generate(payload: dict) -> dict:
    body = json.dumps(payload, ensure_ascii=False).encode()
    req = request.Request(f"{settings.agent_url.rstrip('/')}/v1/agent/cases/generate", data=body, headers={"Content-Type": "application/json"}, method="POST")
    try:
        with request.urlopen(req, timeout=12) as response:
            return json.loads(response.read().decode())
    except Exception as exc:
        raise RuntimeError(f"Agent 服务不可用: {exc}") from exc
