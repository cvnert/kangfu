from fastapi import APIRouter, Depends

from .common import dump, fail, new_id, ok
from .db import connect, row_dict
from .schemas import DimensionCreate, GradingRulesUpdate
from .security import require_role


router = APIRouter(prefix="/v1/teacher", tags=["评分规则与分析"])


@router.get("/dimensions")
def list_dimensions(module: str | None = None, _: dict = Depends(require_role("teacher", "admin"))):
    query, args = "SELECT * FROM dimensions WHERE enabled = 1", []
    if module: query += " AND module = %s"; args.append(module)
    query += " ORDER BY module, sort_order"
    with connect() as conn: rows = conn.execute(query, args).fetchall()
    return ok([row_dict(x) for x in rows])


@router.post("/dimensions")
def create_dimension(body: DimensionCreate, _: dict = Depends(require_role("teacher", "admin"))):
    with connect() as conn:
        try:
            conn.execute("INSERT INTO dimensions VALUES (%s,%s,%s,%s,%s,1)", (new_id("dim"), body.module, body.name, body.max_score, body.sort_order)); conn.commit()
        except Exception: fail("duplicate", "评分维度已存在", 409)
    return ok(body.model_dump())


@router.put("/dimensions/{dimension_id}")
def update_dimension(dimension_id: str, body: DimensionCreate, _: dict = Depends(require_role("teacher", "admin"))):
    with connect() as conn:
        cur = conn.execute("UPDATE dimensions SET module = %s, name = %s, max_score = %s, sort_order = %s WHERE id = %s", (body.module, body.name, body.max_score, body.sort_order, dimension_id))
        if not cur.rowcount: fail("not_found", "评分维度不存在", 404)
        conn.commit()
    return ok({"id": dimension_id, **body.model_dump()})


@router.delete("/dimensions/{dimension_id}")
def delete_dimension(dimension_id: str, _: dict = Depends(require_role("teacher", "admin"))):
    with connect() as conn:
        row = conn.execute("SELECT module FROM dimensions WHERE id = %s AND enabled = 1", (dimension_id,)).fetchone()
        if not row: fail("not_found", "评分维度不存在", 404)
        count = conn.execute("SELECT COUNT(*) AS count FROM dimensions WHERE module = %s AND enabled = 1", (row["module"],)).fetchone()["count"]
        if count <= 1: fail("last_dimension", "每个环节至少保留一个评分维度", 422)
        conn.execute("UPDATE dimensions SET enabled = 0 WHERE id = %s", (dimension_id,)); conn.commit()
    return ok({"deleted": True})


@router.get("/grading-rules")
def get_rules(_: dict = Depends(require_role("teacher", "admin"))):
    import json
    with connect() as conn: row = conn.execute("SELECT rules_json FROM grading_rules WHERE id = 1").fetchone()
    return ok(json.loads(row["rules_json"]))


@router.put("/grading-rules")
def update_rules(body: GradingRulesUpdate, _: dict = Depends(require_role("teacher", "admin"))):
    if set(body.weights) != {"inquiry", "assessment", "treatment", "education"} or abs(sum(body.weights.values()) - 1) > 0.001: fail("invalid_weights", "四个环节权重必须完整且合计为 1", 422)
    if body.passLine >= body.excellentLine: fail("invalid_lines", "优秀线必须高于及格线", 422)
    with connect() as conn: conn.execute("UPDATE grading_rules SET rules_json = %s, updated_at = %s WHERE id = 1", (dump(body.model_dump()), "2026-01-01T00:00:00Z")); conn.commit()
    return ok(body.model_dump())
