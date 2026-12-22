from datetime import datetime
from typing import Any, Literal

from pydantic import BaseModel, ConfigDict, Field


class LoginRequest(BaseModel):
    username: str = Field(min_length=1, max_length=64)
    password: str = Field(min_length=1, max_length=128)


class LoginResponse(BaseModel):
    access_token: str
    token_type: str = "bearer"
    user: dict[str, Any]


class PageMeta(BaseModel):
    page: int
    limit: int
    total: int


class CaseCreate(BaseModel):
    title: str = Field(min_length=2, max_length=200)
    rehab_type_id: str
    disease_id: str
    difficulty: Literal["基础", "进阶", "挑战"] = "基础"
    source: Literal["manual", "import", "ai"] = "manual"
    patient: dict[str, Any] = Field(default_factory=dict)
    content: dict[str, Any] = Field(default_factory=dict)
    tags: list[str] = Field(default_factory=list)


class CaseUpdate(BaseModel):
    model_config = ConfigDict(extra="forbid")
    title: str | None = Field(default=None, min_length=2, max_length=200)
    rehab_type_id: str | None = None
    disease_id: str | None = None
    difficulty: Literal["基础", "进阶", "挑战"] | None = None
    patient: dict[str, Any] | None = None
    content: dict[str, Any] | None = None
    tags: list[str] | None = None
    status: Literal["draft", "published", "archived"] | None = None


class AssignmentCreate(BaseModel):
    title: str = Field(min_length=2, max_length=200)
    case_id: str
    class_ids: list[str] = Field(min_length=1)
    deadline: datetime | None = None


class AssignmentUpdate(BaseModel):
    title: str | None = Field(default=None, min_length=2, max_length=200)
    deadline: datetime | None = None
    status: Literal["ongoing", "closed"] | None = None


class SubmissionCreate(BaseModel):
    assignment_id: str | None = None
    case_id: str
    module: Literal["inquiry", "assessment", "treatment", "education"]
    payload: dict[str, Any] = Field(default_factory=dict)
    elapsed_seconds: int = Field(default=0, ge=0, le=86_400)


class SubmissionAdjust(BaseModel):
    score: float | None = Field(default=None, ge=0, le=100)
    reason: str | None = Field(default=None, max_length=500)


class ClassCreate(BaseModel):
    name: str = Field(min_length=2, max_length=100)
    grade: str = ""
    major: str = "康复治疗学"
    teacher: str = ""
    semester_id: str


class StudentCreate(BaseModel):
    sid: str = Field(min_length=3, max_length=32)
    name: str = Field(min_length=1, max_length=50)
    sex: str = ""
    class_id: str
    password: str = Field(default="123456", min_length=6, max_length=128)


class TaxonomyCreate(BaseModel):
    name: str = Field(min_length=1, max_length=80)
    rehab_type_id: str | None = None
    sort_order: int = Field(default=0, ge=0)


class DimensionCreate(BaseModel):
    module: Literal["inquiry", "assessment", "treatment", "education"]
    name: str = Field(min_length=1, max_length=100)
    max_score: float = Field(gt=0, le=100)
    sort_order: int = Field(default=0, ge=0)


class GradingRulesUpdate(BaseModel):
    weights: dict[str, float]
    passLine: float = Field(ge=0, le=100)
    excellentLine: float = Field(ge=0, le=100)
    takeRule: Literal["highest", "first", "latest", "average"] = "latest"


class SemesterCreate(BaseModel):
    name: str = Field(min_length=2, max_length=100)
    academic_year: str = Field(min_length=4, max_length=30)
    term: str = Field(min_length=1, max_length=30)


class AgentGenerateRequest(BaseModel):
    rehab_type: str
    disease: str
    difficulty: Literal["基础", "进阶", "挑战"] = "基础"
    count: int = Field(default=1, ge=1, le=10)


class PublishCasesRequest(BaseModel):
    case_ids: list[str] = Field(min_length=1)
    rehab_type_id: str
    disease_id: str
