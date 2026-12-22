from fastapi import APIRouter, Depends

from .common import fail, new_id, now_iso, ok
from .db import connect, row_dict
from .schemas import AssignmentCreate, AssignmentUpdate
from .security import require_role


router = APIRouter(prefix="/v1/teacher", tags=["作业"])


@router.get("/assignments")
def list_assignments(_: dict = Depends(require_role("teacher", "admin"))):
    with connect() as conn:
        rows = conn.execute("SELECT a.*, c.title AS case_title FROM assignments a JOIN cases c ON c.id = a.case_id ORDER BY a.created_at DESC").fetchall()
        result = []
        for row in rows:
            item = row_dict(row)
            item["class_ids"] = [x["class_id"] for x in conn.execute("SELECT class_id FROM assignment_classes WHERE assignment_id = %s", (row["id"],)).fetchall()]
            result.append(item)
    return ok(result)


@router.post("/assignments")
def create_assignment(body: AssignmentCreate, user: dict = Depends(require_role("teacher", "admin"))):
    aid, now = new_id("assignment"), now_iso()
    with connect() as conn:
        if not conn.execute("SELECT 1 FROM cases WHERE id = %s AND status = 'published'", (body.case_id,)).fetchone():
            fail("case_not_published", "只有已发布病例才能布置作业", 422)
        for class_id in body.class_ids:
            if not conn.execute("SELECT 1 FROM classes WHERE id = %s", (class_id,)).fetchone():
                fail("not_found", f"班级不存在: {class_id}", 404)
        semester = conn.execute("SELECT id FROM semesters WHERE is_active = 1 LIMIT 1").fetchone()
        if not semester: fail("no_active_semester", "当前没有启用学期", 422)
        conn.execute("INSERT INTO assignments VALUES (%s,%s,%s,%s,%s,%s,%s,%s)", (aid, body.title, body.case_id, semester["id"], body.deadline.isoformat() if body.deadline else None, "ongoing", user["sub"], now))
        conn.executemany("INSERT INTO assignment_classes VALUES (%s,%s)", [(aid, cid) for cid in body.class_ids]); conn.commit()
    return ok({"id": aid, "status": "ongoing"})


@router.patch("/assignments/{assignment_id}")
def update_assignment(assignment_id: str, body: AssignmentUpdate, _: dict = Depends(require_role("teacher", "admin"))):
    updates = body.model_dump(exclude_none=True)
    if "deadline" in updates: updates["deadline"] = updates["deadline"].isoformat() if updates["deadline"] else None
    with connect() as conn:
        if not conn.execute("SELECT 1 FROM assignments WHERE id = %s", (assignment_id,)).fetchone(): fail("not_found", "作业不存在", 404)
        if updates:
            sets = ", ".join(f"{k} = %s" for k in updates); conn.execute(f"UPDATE assignments SET {sets} WHERE id = %s", list(updates.values()) + [assignment_id]); conn.commit()
        row = conn.execute("SELECT * FROM assignments WHERE id = %s", (assignment_id,)).fetchone()
    return ok(row_dict(row))


@router.post("/assignments/{assignment_id}/close")
def close_assignment(assignment_id: str, _: dict = Depends(require_role("teacher", "admin"))):
    return update_assignment(assignment_id, AssignmentUpdate(status="closed"), _)


@router.get("/assignments/{assignment_id}/classes")
def assignment_classes(assignment_id: str, _: dict = Depends(require_role("teacher", "admin"))):
    with connect() as conn:
        rows = conn.execute("SELECT c.id, c.name, COUNT(DISTINCT st.id) AS student_count, COUNT(DISTINCT s.student_id) AS submitted_students FROM assignment_classes ac JOIN classes c ON c.id = ac.class_id LEFT JOIN students st ON st.class_id = c.id AND st.status = 'active' LEFT JOIN submissions s ON s.assignment_id = ac.assignment_id AND s.student_id = st.id WHERE ac.assignment_id = %s GROUP BY c.id, c.name ORDER BY c.name", (assignment_id,)).fetchall()
    return ok([row_dict(x) for x in rows])


@router.get("/assignments/{assignment_id}/classes/{class_id}/students")
def assignment_students(assignment_id: str, class_id: str, _: dict = Depends(require_role("teacher", "admin"))):
    with connect() as conn:
        rows = conn.execute("SELECT st.id, st.sid, st.name, COUNT(s.id) AS submission_count, MAX(s.submitted_at) AS last_submitted_at FROM students st LEFT JOIN submissions s ON s.assignment_id = %s AND s.student_id = st.id WHERE st.class_id = %s GROUP BY st.id, st.sid, st.name ORDER BY st.sid", (assignment_id, class_id)).fetchall()
    return ok([row_dict(x) for x in rows])
