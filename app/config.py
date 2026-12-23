from __future__ import annotations
import os
from dataclasses import dataclass


@dataclass(frozen=True)
class Settings:
    base_url: str = os.getenv("AGENT_MODEL_BASE_URL", "").rstrip("/")
    api_key: str = os.getenv("AGENT_MODEL_API_KEY", "")
    model: str = os.getenv("AGENT_MODEL", "")
    timeout: int = min(60, max(5, int(os.getenv("AGENT_MODEL_TIMEOUT", "60"))))


settings = Settings()
