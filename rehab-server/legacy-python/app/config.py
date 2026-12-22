from dataclasses import dataclass
import os
from pathlib import Path


@dataclass(frozen=True)
class Settings:
    database_url: str = os.getenv("REHAB_DATABASE_URL", "postgresql://postgres:postgres@127.0.0.1:5432/rehab_platform")
    agent_url: str = os.getenv("REHAB_AGENT_URL", "http://127.0.0.1:8101")
    token_secret: str = os.getenv("REHAB_TOKEN_SECRET", "change-me-in-production")
    cors_origins: tuple[str, ...] = tuple(
        x.strip() for x in os.getenv("REHAB_CORS_ORIGINS", "http://localhost:5500,http://127.0.0.1:5500,null").split(",") if x.strip()
    )


settings = Settings()
