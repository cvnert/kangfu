from fastapi import APIRouter, Depends

from .common import fail, ok
from .db import connect, json_load, row_dict
from .security import require_role


router = APIRouter(prefix="/v1/student", tags=["学生端"])


@router.get("/cases")
def student_cases(rehab_type_id: str | None = None, disease_id: str | None = None, _: dict = Depends(require_role("student"))):
    clauses, args = ["c.status = 'published'"], []
    if rehab_type_id: clauses.append("c.rehab_type_id = %s"); args.append(rehab_type_id)
    if disease_id: clauses.append("c.disease_id = %s"); args.append(disease_id)
    with connect() as conn:
        rows = conn.execute(f"SELECT c.id,c.title,c.rehab_type_id,c.disease_id,c.difficulty,c.patient_json,c.content_json,c.tags_json FROM cases c WHERE {' AND '.join(clauses)} ORDER BY c.updated_at DESC", args).fetchall()
    result = []
    for row in rows:
        item = row_dict(row); item["patient"] = json_load(item.pop("patient_json"), {}); item["content"] = json_load(item.pop("content_json"), {}); item["tags"] = json_load(item.pop("tags_json"), []); result.append(item)
    return ok(result)


@router.get("/assignments")
def student_assignments(user: dict = Depends(require_role("student"))):
    with connect() as conn:
        student = conn.execute("SELECT * FROM students WHERE id = %s", (user.get("student_id"),)).fetchone()
        if not student: fail("student_not_found", "学生档案不存在", 422)
        rows = conn.execute("SELECT a.*, c.title AS case_title FROM assignments a JOIN assignment_classes ac ON ac.assignment_id = a.id JOIN cases c ON c.id = a.case_id WHERE ac.class_id = %s ORDER BY a.created_at DESC", (student["class_id"],)).fetchall()
        result = []
        for row in rows:
            item = row_dict(row)
            item["submitted_modules"] = [x["module"] for x in conn.execute("SELECT DISTINCT module FROM submissions WHERE assignment_id = %s AND student_id = %s", (row["id"], student["id"])).fetchall()]
            result.append(item)
    return ok(result)


@router.get("/submissions")
def student_submissions(user: dict = Depends(require_role("student"))):
    with connect() as conn:
        rows = conn.execute("SELECT * FROM submissions WHERE student_id = %s ORDER BY submitted_at DESC", (user.get("student_id"),)).fetchall()
    return ok([row_dict(x) for x in rows])
