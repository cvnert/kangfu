from collections import defaultdict

from fastapi import FastAPI, HTTPException

from .inquiry import respond
from .coverage import analyze as analyze_coverage
from .llm import model_budget
from .scoring import evaluate, generate_cases
from .schemas import AnalysisRequest, EvaluateRequest, GenerateRequest, InquiryRequest, TrainingQuestionRequest
from .training import generate_question
from .teaching import router as teaching_router
from .education import router as education_router
from .journey import router as journey_router


app = FastAPI(title="康复临床实训 Agent", version="1.0.0")


app.include_router(teaching_router)
app.include_router(education_router)
app.include_router(journey_router)

@app.get("/health")
def health():
    return {"data": {"status": "ok", "service": "rehab-agent"}}


@app.post("/v1/agent/cases/generate")
def generate(body: GenerateRequest):
    try:
        with model_budget():
            cases = generate_cases(body.model_dump())
            return {"data": {"cases": cases, "provider": "model"}}
    except RuntimeError as error:
        raise HTTPException(status_code=503, detail=str(error))


@app.post("/v1/agent/evaluate")
def score(body: EvaluateRequest):
    try:
        with model_budget():
            return {"data": evaluate(body.module, body.case, body.payload, body.rubric)}
    except RuntimeError as error:
        raise HTTPException(status_code=503, detail=str(error))


@app.post("/v1/agent/training/questions")
def training_question(body: TrainingQuestionRequest):
    try:
        with model_budget():
            return {"data": generate_question(body.module, body.topic, body.previous_stem)}
    except RuntimeError as error:
        raise HTTPException(status_code=503, detail=str(error))


@app.post("/v1/agent/analysis")
def analysis(body: AnalysisRequest):
    grouped = defaultdict(list)
    for item in body.submissions:
        if item.get("module") and item.get("score") is not None: grouped[item["module"]].append(float(item["score"]))
    module_scores = {key: round(sum(values) / len(values), 1) for key, values in grouped.items()}
    weakest = min(module_scores, key=module_scores.get) if module_scores else None
    return {"data": {"moduleScores": module_scores, "weakestModule": weakest, "recommendations": [f"优先补强{weakest}环节的结构化练习。"] if weakest else ["暂无足够提交数据，先完成一轮完整实训。"], "provider": "rule"}}


@app.post("/v1/agent/inquiry/coverage")
def coverage(body: EvaluateRequest):
    if body.module != "inquiry":
        raise HTTPException(status_code=422, detail="仅问诊支持信息点覆盖分析")
    try:
        with model_budget():
            return {"data": analyze_coverage(body.case, body.payload)}
    except RuntimeError as error:
        raise HTTPException(status_code=503, detail=str(error))


@app.post("/v1/agent/inquiry/respond")
def inquiry_respond(body: InquiryRequest):
    try:
        with model_budget():
            return {"data": respond(body.case, body.history, body.message, body.memory)}
    except RuntimeError as error:
        raise HTTPException(status_code=503, detail=str(error))
