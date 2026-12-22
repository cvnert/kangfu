from typing import Any, Literal

from pydantic import BaseModel, Field
from .emotion import Persona


class GenerateRequest(BaseModel):
    rehab_type: str = Field(min_length=1, max_length=80)
    disease: str = Field(min_length=1, max_length=80)
    difficulty: Literal["基础", "进阶", "挑战"] = "基础"
    count: int = Field(default=1, ge=1, le=10)
    age: int | None = Field(default=None, ge=0, le=120, strict=True)
    personality: Persona = "配合型"
    focus: str = Field(default="", max_length=200)
    source_text: str = Field(default="", max_length=6000)
    previous_titles: list[str] = Field(default_factory=list, max_length=5)


class TrainingQuestionRequest(BaseModel):
    module: Literal["inquiry", "assessment", "treatment", "education"]
    topic: str = Field(default="", max_length=80)
    previous_stem: str = Field(default="", max_length=450)


class EvaluateRequest(BaseModel):
    module: Literal["inquiry", "assessment", "treatment", "education"]
    case: dict[str, Any] = Field(default_factory=dict)
    payload: dict[str, Any] = Field(default_factory=dict)
    rubric: list[dict[str, Any]] = Field(default_factory=list, max_length=30)


class AnalysisRequest(BaseModel):
    submissions: list[dict[str, Any]] = Field(default_factory=list)


class InquiryRequest(BaseModel):
    case: dict[str, Any] = Field(default_factory=dict)
    history: list[dict[str, str]] = Field(default_factory=list, max_length=2000)
    memory: dict[str, Any] = Field(default_factory=dict)
    message: str = Field(min_length=1, max_length=2000)
