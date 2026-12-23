from __future__ import annotations
import json
import logging
import socket
import time
from contextlib import contextmanager
from contextvars import ContextVar
from urllib import error, request

from .config import settings

logger = logging.getLogger(__name__)
_deadline = ContextVar("model_request_deadline", default=None)


class ModelError(RuntimeError):
    """A safe error that never includes credentials or request bodies."""


class OutputLimit(ModelError):
    """Internal signal; partial model content is never exposed or persisted."""


@contextmanager
def model_budget(seconds: float = 75):
    existing = _deadline.get()
    token = _deadline.set(existing if existing is not None else time.monotonic() + seconds)
    try:
        yield
    finally:
        _deadline.reset(token)


def configured() -> bool:
    return bool(settings.base_url and settings.api_key and settings.model)


def _complete(system: str, messages: list[dict[str, str]], json_mode: bool, initial_tokens: int = 2200) -> str:
    with model_budget():
        for attempt in range(2):
            concise = "请精简所有说明，只保留必要事实和必需字段，避免重复；直接输出完整结果。" if attempt else ""
            if attempt and json_mode:
                concise += "必须保证JSON闭合。"
            try:
                return _complete_once(system + concise, messages, json_mode, initial_tokens * (attempt + 1))
            except OutputLimit:
                logger.warning("model_output_compaction attempt=%d", attempt + 1)
        raise ModelError("模型自动精简后仍未生成完整结果，记录已保留，请稍后再试")


def _complete_once(system: str, messages: list[dict[str, str]], json_mode: bool, max_tokens: int) -> str:
    if not configured():
        raise ModelError("模型服务尚未配置，请联系教师检查服务配置")
    remaining = (_deadline.get() or time.monotonic() + settings.timeout) - time.monotonic()
    if remaining <= 1:
        raise ModelError("本次自动整理用时较长，记录已保留，请稍后重试")
    payload = {"model": settings.model, "temperature": 0.2, "max_tokens": max_tokens,
               "messages": [{"role": "system", "content": system}, *messages]}
    if json_mode:
        payload["response_format"] = {"type": "json_object"}
    req = request.Request(f"{settings.base_url}/v1/chat/completions", data=json.dumps(payload, ensure_ascii=False).encode(),
                          headers={"Content-Type": "application/json", "Authorization": f"Bearer {settings.api_key}"}, method="POST")
    try:
        with request.urlopen(req, timeout=min(settings.timeout, remaining)) as response:
            raw = json.loads(response.read().decode())
    except error.HTTPError as exc:
        logger.warning("model_http_failure status=%d", exc.code)
        if exc.code in (401, 403):
            raise ModelError("模型服务鉴权失败，请联系教师检查密钥或权限") from None
        if exc.code == 429:
            raise ModelError("模型请求过于频繁或额度受限，请稍后重试") from None
        raise ModelError("模型服务返回异常，请稍后重试") from None
    except (TimeoutError, socket.timeout):
        logger.warning("model_timeout seconds=%s", settings.timeout)
        raise ModelError("模型生成超时，记录已保留，请稍后重试") from None
    except (error.URLError, OSError):
        logger.warning("model_connection_failure")
        raise ModelError("无法连接模型服务，请稍后重试") from None
    except (ValueError, UnicodeError):
        raise ModelError("模型响应格式异常，请重试") from None
    try:
        choice = raw["choices"][0]
        content = choice["message"]["content"]
        if choice.get("finish_reason") == "length":
            raise OutputLimit()
        if not isinstance(content, str) or not content.strip():
            raise ModelError("模型未返回有效内容，请重试")
        return content.strip()
    except (KeyError, IndexError, TypeError):
        raise ModelError("模型响应缺少必要字段，请重试") from None


def complete_json(system: str, user: str, *, initial_tokens: int = 2200) -> dict:
    content = _complete(system, [{"role": "user", "content": user}], True, initial_tokens)
    if content.startswith("```") and content.endswith("```"):
        content = content.split("\n", 1)[-1].rsplit("```", 1)[0].strip()
    try:
        parsed = json.loads(content)
    except ValueError:
        raise ModelError("模型返回的 JSON 无法解析，请重试") from None
    if not isinstance(parsed, dict):
        raise ModelError("模型未返回 JSON 对象，请重试")
    return parsed


def complete_text(system: str, messages: list[dict[str, str]]) -> str:
    return _complete(system, messages, False)
