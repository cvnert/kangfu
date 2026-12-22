from collections import defaultdict

from fastapi import APIRouter, Depends

from .common import ok
from .db import connect, json_load
from .security import require_role


router = APIRouter(prefix="/v1/teacher", tags=["学情分析"])


@router.get("/analysis")
def analysis(assignment_id: str | None = None, class_id: str | None = None, _: dict = Depends(require_role("teacher", "admin"))):
    clauses, args = ["1=1"], []
    if assignment_id: clauses.append("s.assignment_id = %s"); args.append(assignment_id)
    if class_id: clauses.append("st.class_id = %s"); args.append(class_id)
    with connect() as conn:
        rows = conn.execute(f"SELECT s.module, s.ai_score, s.teacher_score, s.dimensions_json FROM submissions s JOIN students st ON st.id = s.student_id WHERE {' AND '.join(clauses)}", args).fetchall()
    grouped = defaultdict(list); dims = defaultdict(lambda: [0.0, 0])
    for row in rows:
        score = row["teacher_score"] if row["teacher_score"] is not None else row["ai_score"]
        grouped[row["module"]].append(float(score))
        for dim in json_load(row["dimensions_json"], []):
            if dim.get("max"): dims[(row["module"], dim.get("name", ""))][0] += float(dim.get("score", 0)) / float(dim["max"]); dims[(row["module"], dim.get("name", ""))][1] += 1
    module_scores = {m: round(sum(v) / len(v), 1) if v else None for m, v in grouped.items()}
    dimension_rates = [{"module": m, "name": n, "rate": round(total / count * 100, 1)} for (m, n), (total, count) in dims.items() if count]
    return ok({"sampleCount": len(rows), "moduleScores": module_scores, "dimensionRates": dimension_rates, "recommendation": "优先讲解得分率最低的环节，并针对低于 70% 的维度安排补练。"})


@router.get("/growth")
def growth(student_id: str | None = None, class_id: str | None = None, _: dict = Depends(require_role("teacher", "admin"))):
    clauses, args = ["1=1"], []
    if student_id: clauses.append("s.id = %s"); args.append(student_id)
    if class_id: clauses.append("s.class_id = %s"); args.append(class_id)
    with connect() as conn:
        rows = conn.execute(f"SELECT st.id, st.sid, st.name, sub.module, sub.ai_score, sub.teacher_score, sub.submitted_at FROM students st JOIN submissions sub ON sub.student_id = st.id WHERE {' AND '.join(clauses)} ORDER BY sub.submitted_at", args).fetchall()
    grouped = defaultdict(list)
    for row in rows:
        grouped[row["id"]].append({"module": row["module"], "score": row["teacher_score"] if row["teacher_score"] is not None else row["ai_score"], "submittedAt": row["submitted_at"]})
    return ok([{ "studentId": sid, "timeline": entries } for sid, entries in grouped.items()])
