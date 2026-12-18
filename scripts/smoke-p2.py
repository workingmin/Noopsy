#!/usr/bin/env python3
"""P2 vertical-slice smoke test against a seeded development database.

Covers: class-code login -> assessment task -> answers -> synchronous scoring ->
red alert -> staff review -> case transitions -> school dashboard.
"""

from __future__ import annotations

import argparse
import http.cookiejar
import json
import sys
import urllib.error
import urllib.request
import uuid


class Client:
    def __init__(self, base: str) -> None:
        self.base = base.rstrip("/")
        self.jar = http.cookiejar.CookieJar()
        self.opener = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(self.jar))

    def call(self, method: str, path: str, body: object | None = None, headers: dict[str, str] | None = None):
        data = None if body is None else json.dumps(body, ensure_ascii=False).encode("utf-8")
        request = urllib.request.Request(self.base + path, data=data, method=method)
        if data is not None:
            request.add_header("Content-Type", "application/json")
        for key, value in (headers or {}).items():
            request.add_header(key, value)
        try:
            with self.opener.open(request, timeout=15) as response:
                payload = json.loads(response.read().decode("utf-8"))
                return response.status, payload, response.headers
        except urllib.error.HTTPError as exc:
            raw = exc.read().decode("utf-8", errors="replace")
            raise SystemExit(f"{method} {path} -> {exc.code}: {raw}") from exc


def ok(status: int, payload: dict, expected: int, label: str) -> dict:
    if status != expected or payload.get("code") != "OK":
        raise SystemExit(f"{label}: unexpected response {status} {payload}")
    return payload.get("data")


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--base", default="http://127.0.0.1:9200")
    parser.add_argument("--school-code", default="3301060001")
    parser.add_argument("--class-code", default="7-3-2026")
    parser.add_argument("--student-name", default="林小满")
    parser.add_argument("--teacher-tenant", default="22222222-2222-4222-8222-222222222222")
    parser.add_argument("--teacher-subject", default="44444444-4444-4444-8444-444444444441")
    args = parser.parse_args()

    student = Client(args.base)
    status, payload, _ = student.call("POST", "/api/v1/auth/class-code/sessions", {
        "school_code": args.school_code,
        "class_code": args.class_code,
        "student_name": args.student_name,
    })
    login = ok(status, payload, 200, "class-code login")

    status, payload, _ = student.call("GET", "/api/v1/student/assessment-tasks")
    tasks = ok(status, payload, 200, "task list")["items"]
    if not tasks:
        raise SystemExit("task list is empty; run scripts/seed-dev.sh first")
    task_id = tasks[0]["id"]

    status, payload, _ = student.call("GET", f"/api/v1/student/assessment-tasks/{task_id}")
    task = ok(status, payload, 200, "task detail")
    items = task["items"]

    status, payload, _ = student.call("POST", f"/api/v1/student/assessment-tasks/{task_id}/sessions", {})
    session = ok(status, payload, 201, "start session")
    session_id = session["id"]

    answers = []
    for index, item in enumerate(items):
        answers.append({"item_id": item["id"], "value": 0 if index == len(items) - 1 else 3})
    status, payload, _ = student.call("PATCH", f"/api/v1/student/assessment-sessions/{session_id}/answers", {
        "answers": answers,
        "client_seq": 1,
    })
    ok(status, payload, 200, "save answers")

    status, payload, _ = student.call("POST", f"/api/v1/student/assessment-sessions/{session_id}/submissions", {
        "submitted_at": "2026-12-18T23:00:00+08:00",
        "duration_seconds": 600,
        "client_seq": 2,
    }, {"Idempotency-Key": str(uuid.uuid4())})
    submitted = ok(status, payload, 202, "submit")
    if submitted["status"] != "scored" or not submitted.get("alert_id"):
        raise SystemExit(f"submit did not create a scored alert: {submitted}")
    alert_id = submitted["alert_id"]

    status, payload, _ = student.call("GET", f"/api/v1/student/assessment-sessions/{session_id}/result")
    result = ok(status, payload, 200, "result")
    if result["alert_id"] != alert_id:
        raise SystemExit("result alert mismatch")

    staff = Client(args.base)
    status, payload, _ = staff.call("POST", "/api/v1/auth/dev-sessions", {
        "terminal": "s3",
        "role": "psy_teacher",
        "name": "王老师",
        "tenant_id": args.teacher_tenant,
        "subject": args.teacher_subject,
    })
    if status != 201:
        raise SystemExit(f"staff session failed: {status} {payload}")

    status, payload, headers = staff.call("GET", f"/api/v1/staff/alerts/{alert_id}")
    alert = ok(status, payload, 200, "alert detail")
    version = int(headers.get("ETag", '"0"').strip('"'))

    status, payload, _ = staff.call("POST", f"/api/v1/staff/alerts/{alert_id}/reviews", {
        "decision": "confirm",
        "disposition": "refer_org",
        "reason": "smoke test: 转介区心理中心",
        "evidence_refs": [],
        "assignee_id": args.teacher_subject,
    }, {"If-Match": f'"{version}"', "Idempotency-Key": str(uuid.uuid4())})
    review = ok(status, payload, 200, "alert review")
    case_id = review["case_id"]

    status, payload, headers = staff.call("GET", f"/api/v1/staff/cases/{case_id}")
    ok(status, payload, 200, "case detail")
    case_version = int(headers.get("ETag", '"0"').strip('"'))

    for action, target in (("start_serving", "serving"), ("start_follow_up", "follow_up"), ("close", "closed")):
        status, payload, _ = staff.call("POST", f"/api/v1/staff/cases/{case_id}/transitions", {
            "action": action,
            "to_status": target,
            "reason": f"smoke test: {action}",
        }, {"If-Match": f'"{case_version}"', "Idempotency-Key": str(uuid.uuid4())})
        transition = ok(status, payload, 200, f"case {action}")
        case_version = transition["version"]

    status, payload, _ = staff.call("GET", "/api/v1/staff/dashboard/school")
    dashboard = ok(status, payload, 200, "dashboard")
    if dashboard["totals"]["submitted"] < 1:
        raise SystemExit(f"dashboard did not count submission: {dashboard}")

    print(json.dumps({
        "student": login["student"],
        "session_id": session_id,
        "total_score": submitted["total_score"],
        "risk_level": submitted["risk_level"],
        "alert_id": alert["id"],
        "case_id": case_id,
        "case_status": "closed",
        "dashboard": dashboard["totals"],
    }, ensure_ascii=False, indent=2))
    return 0


if __name__ == "__main__":
    sys.exit(main())
