import json
from typing import Any

import psycopg
from psycopg.rows import dict_row

from .config import settings
from .security import hash_password


SCHEMA = """
CREATE TABLE IF NOT EXISTS users (
  id TEXT PRIMARY KEY, username TEXT UNIQUE NOT NULL, password_hash TEXT NOT NULL,
  role TEXT NOT NULL CHECK(role IN ('teacher','admin','student')), display_name TEXT NOT NULL,
  student_id TEXT, created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS semesters (
  id TEXT PRIMARY KEY, name TEXT NOT NULL, academic_year TEXT NOT NULL, term TEXT NOT NULL,
  is_active INTEGER NOT NULL DEFAULT 0, is_archived INTEGER NOT NULL DEFAULT 0, created_at TEXT NOT NULL, archived_at TEXT
);
CREATE TABLE IF NOT EXISTS classes (
  id TEXT PRIMARY KEY, name TEXT NOT NULL, grade TEXT, major TEXT, teacher TEXT, semester_id TEXT NOT NULL,
  is_archived INTEGER NOT NULL DEFAULT 0, created_at TEXT NOT NULL,
  FOREIGN KEY(semester_id) REFERENCES semesters(id)
);
CREATE TABLE IF NOT EXISTS students (
  id TEXT PRIMARY KEY, sid TEXT UNIQUE NOT NULL, name TEXT NOT NULL, sex TEXT, class_id TEXT NOT NULL,
  semester_id TEXT NOT NULL, status TEXT NOT NULL DEFAULT 'active', password_hash TEXT NOT NULL,
  created_at TEXT NOT NULL, FOREIGN KEY(class_id) REFERENCES classes(id), FOREIGN KEY(semester_id) REFERENCES semesters(id)
);
CREATE TABLE IF NOT EXISTS rehab_types (
  id TEXT PRIMARY KEY, name TEXT UNIQUE NOT NULL, sort_order INTEGER NOT NULL DEFAULT 0, enabled INTEGER NOT NULL DEFAULT 1
);
CREATE TABLE IF NOT EXISTS diseases (
  id TEXT PRIMARY KEY, rehab_type_id TEXT NOT NULL, name TEXT NOT NULL, sort_order INTEGER NOT NULL DEFAULT 0,
  UNIQUE(rehab_type_id, name), FOREIGN KEY(rehab_type_id) REFERENCES rehab_types(id)
);
CREATE TABLE IF NOT EXISTS cases (
  id TEXT PRIMARY KEY, title TEXT NOT NULL, rehab_type_id TEXT NOT NULL, disease_id TEXT NOT NULL,
  difficulty TEXT NOT NULL, source TEXT NOT NULL, status TEXT NOT NULL DEFAULT 'draft', patient_json TEXT NOT NULL,
  content_json TEXT NOT NULL, tags_json TEXT NOT NULL, created_by TEXT NOT NULL, created_at TEXT NOT NULL, updated_at TEXT NOT NULL,
  FOREIGN KEY(rehab_type_id) REFERENCES rehab_types(id), FOREIGN KEY(disease_id) REFERENCES diseases(id)
);
CREATE TABLE IF NOT EXISTS assignments (
  id TEXT PRIMARY KEY, title TEXT NOT NULL, case_id TEXT NOT NULL, semester_id TEXT NOT NULL,
  deadline TEXT, status TEXT NOT NULL DEFAULT 'ongoing', created_by TEXT NOT NULL, created_at TEXT NOT NULL,
  FOREIGN KEY(case_id) REFERENCES cases(id), FOREIGN KEY(semester_id) REFERENCES semesters(id)
);
CREATE TABLE IF NOT EXISTS assignment_classes (
  assignment_id TEXT NOT NULL, class_id TEXT NOT NULL, PRIMARY KEY(assignment_id, class_id),
  FOREIGN KEY(assignment_id) REFERENCES assignments(id) ON DELETE CASCADE, FOREIGN KEY(class_id) REFERENCES classes(id)
);
CREATE TABLE IF NOT EXISTS dimensions (
  id TEXT PRIMARY KEY, module TEXT NOT NULL, name TEXT NOT NULL, max_score REAL NOT NULL, sort_order INTEGER NOT NULL DEFAULT 0,
  enabled INTEGER NOT NULL DEFAULT 1, UNIQUE(module, name)
);
CREATE TABLE IF NOT EXISTS grading_rules (
  id INTEGER PRIMARY KEY CHECK(id = 1), rules_json TEXT NOT NULL, updated_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS submissions (
  id TEXT PRIMARY KEY, assignment_id TEXT, case_id TEXT NOT NULL, student_id TEXT NOT NULL, module TEXT NOT NULL,
  payload_json TEXT NOT NULL, dimensions_json TEXT NOT NULL, suggestions_json TEXT NOT NULL,
  ai_score REAL NOT NULL, teacher_score REAL, elapsed_seconds INTEGER NOT NULL DEFAULT 0, status TEXT NOT NULL DEFAULT 'submitted',
  submitted_at TEXT NOT NULL, adjusted_by TEXT, adjusted_at TEXT, adjustment_reason TEXT,
  FOREIGN KEY(assignment_id) REFERENCES assignments(id), FOREIGN KEY(case_id) REFERENCES cases(id), FOREIGN KEY(student_id) REFERENCES students(id)
);
CREATE TABLE IF NOT EXISTS audit_logs (
  id BIGSERIAL PRIMARY KEY, actor_id TEXT NOT NULL, action TEXT NOT NULL, resource TEXT NOT NULL,
  resource_id TEXT, detail_json TEXT NOT NULL, created_at TEXT NOT NULL
);
"""


def connect():
    return psycopg.connect(settings.database_url, row_factory=dict_row)


def init_db() -> None:
    with connect() as conn:
        for statement in SCHEMA.split(";"):
            statement = statement.strip()
            if statement:
                conn.execute(statement)
        seed_db(conn)


def seed_db(conn) -> None:
    now = "2026-01-01T00:00:00Z"
    if conn.execute("SELECT 1 FROM users LIMIT 1").fetchone():
        return
    conn.execute("INSERT INTO semesters VALUES (%s,%s,%s,%s,%s,%s,%s,%s)", ("sem_demo", "2026-2027学年第一学期", "2026-2027", "第一学期", 1, 0, now, None))
    for cid, name in [("cls_demo", "康复治疗学2601班"), ("cls_demo2", "康复治疗学2602班")]:
        conn.execute("INSERT INTO classes VALUES (%s,%s,%s,%s,%s,%s,%s,%s)", (cid, name, "2026级", "康复治疗学", "王老师", "sem_demo", 0, now))
    conn.execute("INSERT INTO users VALUES (%s,%s,%s,%s,%s,%s,%s)", ("usr_teacher", "teacher", hash_password("123456"), "teacher", "王老师", None, now))
    conn.execute("INSERT INTO users VALUES (%s,%s,%s,%s,%s,%s,%s)", ("usr_admin", "admin", hash_password("123456"), "admin", "系统管理员", None, now))
    types = [("type_neuro", "神经康复", 1), ("type_msk", "肌肉骨骼康复", 2), ("type_ger", "老年康复", 3), ("type_vis", "内脏康复", 4)]
    for row in types: conn.execute("INSERT INTO rehab_types VALUES (%s,%s,%s,1)", row)
    diseases = [("dis_stroke", "type_neuro", "脑卒中"), ("dis_spinal", "type_neuro", "脊髓损伤"), ("dis_fracture", "type_msk", "骨折术后"), ("dis_copd", "type_vis", "慢阻肺"), ("dis_fall", "type_ger", "跌倒后功能下降")]
    for i, (did, tid, name) in enumerate(diseases, 1): conn.execute("INSERT INTO diseases VALUES (%s,%s,%s,%s)", (did, tid, name, i))
    for i, (name, sex, cls) in enumerate([("张同学", "女", "cls_demo"), ("李同学", "男", "cls_demo"), ("王同学", "女", "cls_demo2")], 1):
        sid, student_id, user_id = f"2026{i:04d}", f"stu_{i}", f"usr_student_{i}"
        conn.execute("INSERT INTO students VALUES (%s,%s,%s,%s,%s,%s,%s,%s,%s)", (student_id, sid, name, sex, cls, "sem_demo", "active", hash_password("123456"), now))
        conn.execute("INSERT INTO users VALUES (%s,%s,%s,%s,%s,%s,%s)", (user_id, sid, hash_password("123456"), "student", name, student_id, now))
    defaults = {"inquiry": [("信息采集完整性", 30), ("问诊条理性", 25), ("沟通技巧", 25), ("人文关怀", 20)], "assessment": [("评定项目选择", 30), ("操作规范", 25), ("结果判读", 25), ("记录完整性", 20)], "treatment": [("目标设定", 25), ("治疗手段选择", 30), ("剂量与频次", 25), ("计划完整性", 20)], "education": [("内容准确性", 30), ("表达通俗性", 25), ("要点覆盖度", 25), ("沟通态度", 20)]}
    for module, rows in defaults.items():
        for order, (name, score) in enumerate(rows): conn.execute("INSERT INTO dimensions VALUES (%s,%s,%s,%s,%s,1)", (f"dim_{module}_{order}", module, name, score, order))
    conn.execute("INSERT INTO grading_rules VALUES (1,%s,%s)", (json.dumps({"weights": {"inquiry": 0.3, "assessment": 0.25, "treatment": 0.25, "education": 0.2}, "passLine": 60, "excellentLine": 85, "takeRule": "latest"}, ensure_ascii=False), now))


def row_dict(row: dict | None) -> dict[str, Any] | None:
    return dict(row) if row else None


def json_load(value: str, default: Any = None) -> Any:
    try: return json.loads(value)
    except (TypeError, json.JSONDecodeError): return default
