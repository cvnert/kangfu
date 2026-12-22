from fastapi import APIRouter, Depends, Query

from .common import dump, fail, new_id, now_iso, ok
from .db import connect, row_dict
from .schemas import ClassCreate, StudentCreate
from .security import hash_password, require_role


router = APIRouter(prefix="/v1/teacher", tags=["班级与学生"])


@router.get("/classes")
def list_classes(semester_id: str | None = None, _: dict = Depends(require_role("teacher", "admin"))):
    query = "SELECT c.*, s.name AS semester_name FROM classes c JOIN semesters s ON s.id = c.semester_id"
    args: tuple = ()
    if semester_id:
        query += " WHERE c.semester_id = %s"
        args = (semester_id,)
    query += " ORDER BY c.created_at DESC"
    with connect() as conn:
        rows = conn.execute(query, args).fetchall()
        result = []
        for row in rows:
            item = row_dict(row)
            item["student_count"] = conn.execute("SELECT COUNT(*) AS count FROM students WHERE class_id = %s AND status = 'active'", (row["id"],)).fetchone()["count"]
            result.append(item)
    return ok(result)


@router.post("/classes")
def create_class(body: ClassCreate, _: dict = Depends(require_role("teacher", "admin"))):
    with connect() as conn:
        if not conn.execute("SELECT 1 FROM semesters WHERE id = %s", (body.semester_id,)).fetchone():
            fail("not_found", "学期不存在", 404)
        item = (new_id("class"), body.name, body.grade, body.major, body.teacher, body.semester_id, 0, now_iso())
        conn.execute("INSERT INTO classes VALUES (%s,%s,%s,%s,%s,%s,%s,%s)", item)
        conn.commit()
    return ok({"id": item[0], "name": body.name})


@router.get("/students")
def list_students(class_id: str | None = None, keyword: str | None = Query(default=None, max_length=80), page: int = Query(default=1, ge=1), limit: int = Query(default=20, ge=1, le=100), _: dict = Depends(require_role("teacher", "admin"))):
    clauses, args = ["1=1"], []
    if class_id:
        clauses.append("s.class_id = %s"); args.append(class_id)
    if keyword:
        clauses.append("(s.sid LIKE %s OR s.name LIKE %s)"); args += [f"%{keyword}%", f"%{keyword}%"]
    with connect() as conn:
        total = conn.execute(f"SELECT COUNT(*) AS count FROM students s WHERE {' AND '.join(clauses)}", args).fetchone()["count"]
        rows = conn.execute(f"SELECT s.*, c.name AS class_name FROM students s JOIN classes c ON c.id = s.class_id WHERE {' AND '.join(clauses)} ORDER BY s.sid LIMIT %s OFFSET %s", args + [limit, (page - 1) * limit]).fetchall()
    result = [row_dict(x) for x in rows]
    for item in result:
        item.pop("password_hash", None)
    return ok(result, {"page": page, "limit": limit, "total": total})


@router.post("/students")
def create_student(body: StudentCreate, _: dict = Depends(require_role("teacher", "admin"))):
    with connect() as conn:
        cls = conn.execute("SELECT * FROM classes WHERE id = %s", (body.class_id,)).fetchone()
        if not cls:
            fail("not_found", "班级不存在", 404)
        if conn.execute("SELECT 1 FROM students WHERE sid = %s", (body.sid,)).fetchone():
            fail("duplicate", "学号已存在", 409)
        student_id, user_id, now = new_id("stu"), new_id("usr"), now_iso()
        conn.execute("INSERT INTO students VALUES (%s,%s,%s,%s,%s,%s,%s,%s,%s)", (student_id, body.sid, body.name, body.sex, body.class_id, cls["semester_id"], "active", hash_password(body.password), now))
        conn.execute("INSERT INTO users VALUES (%s,%s,%s,%s,%s,%s,%s)", (user_id, body.sid, hash_password(body.password), "student", body.name, student_id, now))
        conn.commit()
    return ok({"id": student_id, "sid": body.sid, "name": body.name})
