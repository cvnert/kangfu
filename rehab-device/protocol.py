"""Versioned UTF-8 NDJSON protocol shared by the CLI and local bridge."""
import json
import re

MAX_TEXT_BYTES = 6000


def make_request(kind, request_id, **payload):
    fields = {"display": {"text"}, "page": {"page"}, "status": {"state"},
              "ping": set(), "clear": set(), "capture": set()}
    if kind not in fields or set(payload) != fields[kind]:
        raise ValueError("不支持的命令或缺少必要参数")
    if not isinstance(request_id, str) or not re.fullmatch(r"[A-Za-z0-9_-]{1,48}", request_id):
        raise ValueError("请求编号无效")
    if kind == "display":
        text = payload["text"]
        if not isinstance(text, str) or not text.strip():
            raise ValueError("请输入要显示的文字")
        if any(ord(c) < 32 and c not in "\n\r\t" for c in text):
            raise ValueError("文字含有不支持的控制字符")
        if len(text.encode("utf-8")) > MAX_TEXT_BYTES:
            raise ValueError("文字过长，请控制在 6000 UTF-8 字节以内（约 2000 个汉字）")
    if kind == "page" and (type(payload["page"]) is not int or payload["page"] < 0):
        raise ValueError("页码必须是非负整数")
    if kind == "status" and payload["state"] not in {"ready", "listening", "thinking", "speaking", "error"}:
        raise ValueError("显示状态无效")
    message = {"v": 1, "id": request_id, "type": kind, **payload}
    return (json.dumps(message, ensure_ascii=False, separators=(",", ":")) + "\n").encode("utf-8")


def text_hash(text):
    value = 2166136261
    for byte in text.encode("utf-8"):
        value = ((value ^ byte) * 16777619) & 0xFFFFFFFF
    return value
