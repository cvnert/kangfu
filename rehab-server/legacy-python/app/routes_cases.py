from fastapi import APIRouter, Depends, Query

from .agent_client import generate
from .common import dump, fail, new_id, now_iso, ok
from .db import connect, json_load, row_dict
from .schemas import AgentGenerateRequest, CaseCreate, CaseUpdate, PublishCasesRequest
from .security import require_role


router = APIRouter(prefix="/v1/teacher", tags=["题库"])


def hydrate(row):
    item = row_dict(row)
    item["patient"] = json_load(item.pop("patient_json"), {})
    item["content"] = json_load(item.pop("content_json"), {})
    item["tags"] = json_load(item.pop("tags_json"), [])
    return item


@router.get("/cases")
def list_cases(status: str | None = None, rehab_type_id: str | None = None, disease_id: str | None = None, page: int = Query(1, ge=1), limit: int = Query(20, ge=1, le=100), _: dict = Depends(require_role("teacher", "admin"))):
    clauses, args = ["1=1"], []
    for field, value in (("status", status), ("rehab_type_id", rehab_type_id), ("disease_id", disease_id)):
        if value:
            clauses.append(f"{field} = %s"); args.append(value)
    with connect() as conn:
        total = conn.execute(f"SELECT COUNT(*) AS count FROM cases WHERE {' AND '.join(clauses)}", args).fetchone()["count"]
        rows = conn.execute(f"SELECT * FROM cases WHERE {' AND '.join(clauses)} ORDER BY updated_at DESC LIMIT %s OFFSET %s", args + [limit, (page - 1) * limit]).fetchall()
    return ok([hydrate(x) for x in rows], {"page": page, "limit": limit, "total": total})


@router.post("/cases")
def create_case(body: CaseCreate, user: dict = Depends(require_role("teacher", "admin"))):
    now = now_iso(); cid = new_id("case")
    with connect() as conn:
        if not conn.execute("SELECT 1 FROM rehab_types WHERE id = %s", (body.rehab_type_id,)).fetchone() or not conn.execute("SELECT 1 FROM diseases WHERE id = %s AND rehab_type_id = %s", (body.disease_id, body.rehab_type_id)).fetchone():
            fail("invalid_taxonomy", "康复类型或病种不存在", 422)
        conn.execute("INSERT INTO cases VALUES (%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s)", (cid, body.title, body.rehab_type_id, body.disease_id, body.difficulty, body.source, "draft", dump(body.patient), dump(body.content), dump(body.tags), user["sub"], now, now))
        conn.commit()
    return ok({"id": cid, "status": "draft"})


@router.put("/cases/{case_id}")
def update_case(case_id: str, body: CaseUpdate, _: dict = Depends(require_role("teacher", "admin"))):
    updates = body.model_dump(exclude_none=True)
    with connect() as conn:
        row = conn.execute("SELECT * FROM cases WHERE id = %s", (case_id,)).fetchone()
        if not row: fail("not_found", "病例不存在", 404)
        mapping = {"patient": "patient_json", "content": "content_json", "tags": "tags_json"}
        sets, args = [], []
        for key, value in updates.items():
            key = mapping.get(key, key)
            sets.append(f"{key} = %s"); args.append(dump(value) if key.endswith("_json") else value)
        if sets:
            sets.append("updated_at = %s"); args += [now_iso(), case_id]
            conn.execute(f"UPDATE cases SET {', '.join(sets)} WHERE id = %s", args); conn.commit()
        current = conn.execute("SELECT * FROM cases WHERE id = %s", (case_id,)).fetchone()
    return ok(hydrate(current))


@router.post("/cases/ai-generate")
def ai_generate(body: AgentGenerateRequest, _: dict = Depends(require_role("teacher", "admin"))):
    try:
        result = generate(body.model_dump())
    except RuntimeError as exc:
        fail("agent_unavailable", str(exc), 503)
    return result


@router.post("/cases/publish")
def publish_cases(body: PublishCasesRequest, _: dict = Depends(require_role("teacher", "admin"))):
    with connect() as conn:
        if not conn.execute("SELECT 1 FROM diseases WHERE id = %s AND rehab_type_id = %s", (body.disease_id, body.rehab_type_id)).fetchone():
            fail("invalid_taxonomy", "康复类型或病种不存在", 422)
        changed = 0
        for case_id in body.case_ids:
            cur = conn.execute("UPDATE cases SET status = 'published', rehab_type_id = %s, disease_id = %s, updated_at = %s WHERE id = %s", (body.rehab_type_id, body.disease_id, now_iso(), case_id))
            changed += cur.rowcount
        conn.commit()
    return ok({"published": changed})
