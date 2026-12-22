from fastapi import APIRouter, Depends

from .common import ok, fail
from .db import connect, row_dict
from .schemas import LoginRequest, LoginResponse
from .security import current_user, issue_token, verify_password


router = APIRouter(prefix="/v1", tags=["认证"])


@router.post("/auth/login", response_model=dict)
@router.post("/teacher/auth/login", response_model=dict)
def login(body: LoginRequest):
    with connect() as conn:
        row = conn.execute("SELECT * FROM users WHERE username = %s", (body.username,)).fetchone()
    if not row or not verify_password(body.password, row["password_hash"]):
        fail("invalid_credentials", "账号或密码错误", 401)
    user = row_dict(row)
    user.pop("password_hash", None)
    return ok(LoginResponse(access_token=issue_token(user), user=user).model_dump())


@router.get("/auth/me", response_model=dict)
@router.get("/teacher/me", response_model=dict)
def me(user: dict = Depends(current_user)):
    return ok(user)


@router.post("/auth/logout", response_model=dict)
@router.post("/teacher/auth/logout", response_model=dict)
def logout(user: dict = Depends(current_user)):
    return ok({"logged_out": True})
