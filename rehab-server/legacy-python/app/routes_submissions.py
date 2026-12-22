from fastapi import APIRouter, Depends, Query

from .agent_client import evaluate
from .common import dump, fail, new_id, now_iso, ok
from .db import connect, json_load, row_dict
from .schemas import SubmissionAdjust, SubmissionCreate
from .security import require_role


router = APIRouter(prefix="/v1", tags=["提交与成绩"])


def hydrate(row):
    item = row_dict(row)
    for key in ("payload_json", "dimensions_json", "suggestions_json"):
        item[key[:-5]] = json_load(item.pop(key), [] if key != "payload_json" else {})
    item["score"] = item["teacher_score"] if item["teacher_score"] is not None else item["ai_score"]
    return item


@router.post("/submissions")
def create_submission(body: SubmissionCreate, user: dict = Depends(require_role("student"))):
    with connect() as conn:
        student = conn.execute("SELECT * FROM students WHERE id = %s", (user.get("student_id"),)).fetchone()
        if not student: fail("student_not_found", "学生账号未绑定学生档案", 422)
        case = conn.execute("SELECT * FROM cases WHERE id = %s AND status = 'published'", (body.case_id,)).fetchone()
        if not case: fail("not_found", "病例不存在或尚未发布", 404)
        if body.assignment_id and not conn.execute("SELECT 1 FROM assignments a JOIN assignment_classes ac ON ac.assignment_id = a.id WHERE a.id = %s AND ac.class_id = %s AND a.status = 'ongoing'", (body.assignment_id, student["class_id"])).fetchone():
            fail("assignment_forbidden", "该作业未分配给当前学生", 403)
    agent_result = evaluate({"module": body.module, "case": {"title": case["title"], "content": json_load(case["content_json"], {})}, "payload": body.payload})
    result = agent_result.get("data", agent_result)
    sid = new_id("submission")
    with connect() as conn:
        conn.execute("INSERT INTO submissions VALUES (%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s)", (sid, body.assignment_id, body.case_id, student["id"], body.module, dump(body.payload), dump(result.get("dimensions", [])), dump(result.get("suggestions", [])), float(result.get("score", 70)), None, body.elapsed_seconds, "submitted", now_iso(), None, None, None))
        conn.commit()
    return ok({"id": sid, "score": float(result.get("score", 70)), "dimensions": result.get("dimensions", []), "suggestions": result.get("suggestions", []), "provider": result.get("provider", "agent")},)


@router.get("/teacher/submissions")
def list_submissions(module: str | None = None, assignment_id: str | None = None, page: int = Query(1, ge=1), limit: int = Query(20, ge=1, le=100), _: dict = Depends(require_role("teacher", "admin"))):
    clauses, args = ["1=1"], []
    if module: clauses.append("s.module = %s"); args.append(module)
    if assignment_id: clauses.append("s.assignment_id = %s"); args.append(assignment_id)
    with connect() as conn:
        total = conn.execute(f"SELECT COUNT(*) AS count FROM submissions s WHERE {' AND '.join(clauses)}", args).fetchone()["count"]
        rows = conn.execute(f"SELECT s.*, st.sid, st.name AS student_name, c.title AS case_title FROM submissions s JOIN students st ON st.id = s.student_id JOIN cases c ON c.id = s.case_id WHERE {' AND '.join(clauses)} ORDER BY s.submitted_at DESC LIMIT %s OFFSET %s", args + [limit, (page - 1) * limit]).fetchall()
    return ok([hydrate(x) for x in rows], {"page": page, "limit": limit, "total": total})


@router.get("/teacher/submissions/{submission_id}")
def get_submission(submission_id: str, _: dict = Depends(require_role("teacher", "admin"))):
    with connect() as conn: row = conn.execute("SELECT * FROM submissions WHERE id = %s", (submission_id,)).fetchone()
    if not row: fail("not_found", "提交记录不存在", 404)
    return ok(hydrate(row))


@router.post("/teacher/submissions/{submission_id}/adjust")
def adjust_submission(submission_id: str, body: SubmissionAdjust, user: dict = Depends(require_role("teacher", "admin"))):
    if body.score is not None and not body.reason: fail("reason_required", "教师调分必须填写理由", 422)
    with connect() as conn:
        if not conn.execute("SELECT 1 FROM submissions WHERE id = %s", (submission_id,)).fetchone(): fail("not_found", "提交记录不存在", 404)
        conn.execute("UPDATE submissions SET teacher_score = %s, adjusted_by = %s, adjusted_at = %s, adjustment_reason = %s WHERE id = %s", (body.score, user["sub"] if body.score is not None else None, now_iso() if body.score is not None else None, body.reason if body.score is not None else None, submission_id)); conn.commit()
        row = conn.execute("SELECT * FROM submissions WHERE id = %s", (submission_id,)).fetchone()
    return ok(hydrate(row))
