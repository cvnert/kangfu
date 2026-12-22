from fastapi import APIRouter, Depends

from .common import fail, new_id, now_iso, ok
from .db import connect, row_dict
from .schemas import SemesterCreate, TaxonomyCreate
from .security import require_role


router = APIRouter(prefix="/v1/teacher", tags=["分类与学期"])


@router.get("/rehab-types")
def list_types():
    with connect() as conn:
        rows = conn.execute("SELECT * FROM rehab_types WHERE enabled = 1 ORDER BY sort_order, id").fetchall()
        result = []
        for row in rows:
            item = row_dict(row)
            item["diseases"] = [row_dict(x) for x in conn.execute("SELECT * FROM diseases WHERE rehab_type_id = %s ORDER BY sort_order, name", (row["id"],)).fetchall()]
            result.append(item)
    return ok(result)


@router.post("/rehab-types")
def create_type(body: TaxonomyCreate, _: dict = Depends(require_role("teacher", "admin"))):
    if body.rehab_type_id:
        fail("invalid_payload", "新增康复类型不能携带 rehab_type_id")
    with connect() as conn:
        try:
            conn.execute("INSERT INTO rehab_types VALUES (%s,%s,%s,1)", (new_id("type"), body.name, body.sort_order))
            conn.commit()
        except Exception:
            fail("duplicate", "康复类型已存在", 409)
    return ok({"name": body.name})


@router.get("/diseases")
def list_diseases(type_id: str | None = None):
    query = "SELECT * FROM diseases"
    args: tuple = ()
    if type_id:
        query += " WHERE rehab_type_id = %s"
        args = (type_id,)
    query += " ORDER BY sort_order, name"
    with connect() as conn:
        rows = conn.execute(query, args).fetchall()
    return ok([row_dict(x) for x in rows])


@router.post("/diseases")
def create_disease(body: TaxonomyCreate, _: dict = Depends(require_role("teacher", "admin"))):
    if not body.rehab_type_id:
        fail("invalid_payload", "病种必须指定 rehab_type_id")
    with connect() as conn:
        if not conn.execute("SELECT 1 FROM rehab_types WHERE id = %s", (body.rehab_type_id,)).fetchone():
            fail("not_found", "康复类型不存在", 404)
        try:
            conn.execute("INSERT INTO diseases VALUES (%s,%s,%s,%s)", (new_id("disease"), body.rehab_type_id, body.name, body.sort_order))
            conn.commit()
        except Exception:
            fail("duplicate", "病种已存在", 409)
    return ok({"name": body.name, "rehab_type_id": body.rehab_type_id},)


@router.get("/semesters")
def list_semesters(_: dict = Depends(require_role("teacher", "admin"))):
    with connect() as conn:
        rows = conn.execute("SELECT * FROM semesters ORDER BY is_active DESC, created_at DESC").fetchall()
    return ok([row_dict(x) for x in rows])


@router.post("/semesters")
def create_semester(body: SemesterCreate, _: dict = Depends(require_role("teacher", "admin"))):
    with connect() as conn:
        item = (new_id("sem"), body.name, body.academic_year, body.term, 0, 0, now_iso(), None)
        conn.execute("INSERT INTO semesters VALUES (%s,%s,%s,%s,%s,%s,%s,%s)", item); conn.commit()
    return ok({"id": item[0], "name": body.name})


@router.post("/semesters/{semester_id}/activate")
def activate_semester(semester_id: str, _: dict = Depends(require_role("teacher", "admin"))):
    with connect() as conn:
        if not conn.execute("SELECT 1 FROM semesters WHERE id = %s AND is_archived = 0", (semester_id,)).fetchone(): fail("not_found", "可启用的学期不存在", 404)
        conn.execute("UPDATE semesters SET is_active = 0 WHERE is_active = 1")
        conn.execute("UPDATE semesters SET is_active = 1 WHERE id = %s", (semester_id,)); conn.commit()
    return ok({"id": semester_id, "is_active": True})


@router.post("/semesters/{semester_id}/archive")
def archive_semester(semester_id: str, _: dict = Depends(require_role("teacher", "admin"))):
    with connect() as conn:
        if not conn.execute("SELECT 1 FROM semesters WHERE id = %s", (semester_id,)).fetchone(): fail("not_found", "学期不存在", 404)
        conn.execute("UPDATE semesters SET is_active = 0, is_archived = 1, archived_at = %s WHERE id = %s", (now_iso(), semester_id)); conn.execute("UPDATE classes SET is_archived = 1 WHERE semester_id = %s", (semester_id,)); conn.commit()
    return ok({"id": semester_id, "is_archived": True})
