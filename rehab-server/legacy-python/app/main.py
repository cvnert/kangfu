from fastapi import FastAPI, Request
from fastapi.exceptions import RequestValidationError
from fastapi.middleware.cors import CORSMiddleware
from fastapi.responses import JSONResponse

from .config import settings
from .db import init_db
from .routes_assignments import router as assignments_router
from .routes_auth import router as auth_router
from .routes_cases import router as cases_router
from .routes_grading import router as grading_router
from .routes_reports import router as reports_router
from .routes_student import router as student_router
from .routes_submissions import router as submissions_router
from .routes_taxonomy import router as taxonomy_router
from .routes_teacher import router as teacher_router


app = FastAPI(title="康复临床实训平台服务端", version="1.0.0", description="学生端与教师端共用的业务 API")
app.add_middleware(CORSMiddleware, allow_origins=list(settings.cors_origins), allow_credentials=True, allow_methods=["GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"], allow_headers=["Authorization", "Content-Type"])


@app.on_event("startup")
def startup():
    init_db()


@app.exception_handler(RequestValidationError)
async def validation_error(_: Request, exc: RequestValidationError):
    return JSONResponse(status_code=422, content={"error": {"code": "validation_error", "message": "请求参数校验失败", "details": exc.errors()}})


@app.exception_handler(Exception)
async def unhandled(_: Request, exc: Exception):
    return JSONResponse(status_code=500, content={"error": {"code": "internal_error", "message": "服务器内部错误", "details": str(exc)}})


@app.get("/health")
def health():
    return {"data": {"status": "ok", "service": "rehab-server"}}


for router in (auth_router, taxonomy_router, teacher_router, cases_router, assignments_router, submissions_router, grading_router, reports_router, student_router):
    app.include_router(router)
