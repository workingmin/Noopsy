#!/usr/bin/env python3
"""Smoke test the S1 video-session slice against a seeded development database.

Covers: dev login -> consent gate -> client-rendered session -> signal batch ->
idempotent retry -> list -> closure -> summary -> staff/counselor reads ->
closed/off capture and authorization negatives.
"""

from __future__ import annotations

import argparse
import hashlib
import hmac
import http.cookiejar
import json
import sys
import time
import urllib.error
import urllib.request
import uuid
from datetime import datetime, timedelta, timezone


class Client:
    def __init__(self, base: str) -> None:
        self.base = base.rstrip("/")
        self.jar = http.cookiejar.CookieJar()
        self.opener = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(self.jar))

    def call(self, method: str, path: str, body: object | None = None,
             headers: dict[str, str] | None = None, expect: int = 200):
        if isinstance(body, (bytes, bytearray)):
            data = bytes(body)
        else:
            data = None if body is None else json.dumps(body, ensure_ascii=False).encode("utf-8")
        request = urllib.request.Request(self.base + path, data=data, method=method)
        if data is not None:
            request.add_header("Content-Type", "application/json")
        for key, value in (headers or {}).items():
            request.add_header(key, value)
        try:
            with self.opener.open(request, timeout=15) as response:
                payload = json.loads(response.read().decode("utf-8"))
                status = response.status
                resp_headers = response.headers
        except urllib.error.HTTPError as exc:
            raw = exc.read().decode("utf-8", errors="replace")
            try:
                payload = json.loads(raw)
            except json.JSONDecodeError:
                raise SystemExit(f"{method} {path} -> {exc.code}: {raw}") from exc
            status = exc.code
            resp_headers = exc.headers
        if status != expect:
            raise SystemExit(f"{method} {path} -> {status}, want {expect}: {payload}")
        return status, payload, resp_headers


def data(payload: dict, label: str) -> dict:
    if payload.get("code") != "OK":
        raise SystemExit(f"{label}: {payload}")
    return payload.get("data") or {}


def fail_code(payload: dict, code: str, label: str) -> None:
    if payload.get("code") != code:
        raise SystemExit(f"{label}: want {code}, got {payload}")


def idempotent() -> dict[str, str]:
    return {"Idempotency-Key": str(uuid.uuid4())}


def sign_callback(secret: str, raw: bytes, timestamp: int) -> str:
    mac = hmac.new(secret.encode("utf-8"), str(timestamp).encode("ascii") + b"." + raw, hashlib.sha256)
    return f"t={timestamp},v1={mac.hexdigest()}"


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--base", default="http://127.0.0.1:9200")
    parser.add_argument("--tenant", default="22222222-2222-4222-8222-222222222222")
    parser.add_argument("--student", default="55555555-5555-4555-8555-555555555551")
    parser.add_argument("--consent", default="bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbb1")
    parser.add_argument("--recording-consent", default="bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbb2")
    parser.add_argument("--storage-secret", default="0123456789abcdef0123456789abcdef")
    parser.add_argument("--conversation", default="aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaa2")
    parser.add_argument("--counselor-user", default="44444444-4444-4444-8444-444444444443")
    parser.add_argument("--class-id", default="33333333-3333-4333-8333-333333333332")
    args = parser.parse_args()

    client = Client(args.base)
    status, payload, _ = client.call("POST", "/api/v1/auth/dev-sessions", {
        "terminal": "s1",
        "role": "student",
        "name": "视频冒烟",
        "tenant_id": args.tenant,
        "student_id": args.student,
    }, expect=201)
    data(payload, "dev login")

    status, payload, _ = client.call("POST", "/api/v1/student/ai/video-sessions", {
        "capture_mode": "on_device",
    }, idempotent(), expect=403)
    fail_code(payload, "VIDEO_CONSENT_MISSING", "create without consent")

    status, payload, _ = client.call("POST", "/api/v1/student/ai/video-sessions", {
        "conversation_id": args.conversation,
        "capture_mode": "on_device",
        "consent_id": args.consent,
        "client": {"platform": "ios", "app_version": "1.0.0", "device_class": "mid"},
    }, idempotent(), expect=201)
    session = data(payload, "create session")
    session_id = session["video_session_id"]
    if session["render_mode"] != "client_avatar" or session["ice"] is not None:
        raise SystemExit(f"unexpected render policy: {session}")
    if session["capture"]["raw_upload"] or session["capture"]["fps"] != 10:
        raise SystemExit(f"unexpected capture policy: {session['capture']}")

    now = datetime.now(timezone(timedelta(hours=8))).replace(microsecond=0)
    start = (now - timedelta(seconds=45)).isoformat()
    end = (now - timedelta(seconds=30)).isoformat()
    signals = [
        {"channel": "face", "feature": "expression_valence", "window_start": start,
         "window_end": end, "value": 0.12, "confidence": 0.81, "quality": 0.93},
        {"channel": "behavior", "feature": "response_latency_ms", "window_start": start,
         "window_end": end, "value": 4200, "confidence": 1.0, "quality": 1.0},
        {"channel": "voice", "feature": "voice_energy", "window_start": start,
         "window_end": end, "value": 0.44, "confidence": 0.7, "quality": 0.8},
    ]
    batch = {"batch_id": "smoke-" + uuid.uuid4().hex, "signals": signals,
             "client_model": {"name": "face-landmark", "version": "2026.12"}}

    status, payload, _ = client.call(
        "POST", f"/api/v1/student/ai/video-sessions/{session_id}/signals", batch, idempotent())
    accepted = data(payload, "signals")
    if accepted["accepted"] != 3 or accepted["duplicates"] != 0:
        raise SystemExit(f"unexpected first batch: {accepted}")

    status, payload, _ = client.call(
        "POST", f"/api/v1/student/ai/video-sessions/{session_id}/signals", batch, idempotent())
    replay = data(payload, "signals replay")
    if replay["accepted"] != 0 or replay["duplicates"] != 3:
        raise SystemExit(f"idempotent retry not deduplicated: {replay}")

    status, payload, _ = client.call("GET", "/api/v1/student/ai/video-sessions?limit=20")
    listed = data(payload, "list sessions")["items"]
    if session_id not in {item["id"] for item in listed}:
        raise SystemExit("created session missing from list")

    status, payload, _ = client.call(
        "POST", f"/api/v1/student/ai/video-sessions/{session_id}/closures", {}, idempotent())
    closure = data(payload, "close session")
    if closure["status"] != "ended" or closure["signal_count"] != 3 or closure["signal_coverage"] != 1:
        raise SystemExit(f"unexpected closure: {closure}")

    status, payload, _ = client.call(
        "POST", f"/api/v1/student/ai/video-sessions/{session_id}/signals", batch, idempotent(), expect=409)
    fail_code(payload, "VIDEO_SESSION_CLOSED", "signal after closure")

    status, payload, _ = client.call(
        "GET", f"/api/v1/student/ai/video-sessions/{session_id}/summary")
    summary = data(payload, "summary")
    if sum(summary["channel_counts"].values()) != 3 or not summary["observations"]:
        raise SystemExit(f"unexpected summary: {summary}")

    clip_path = f"/api/v1/student/ai/video-sessions/{session_id}/clips"
    clip_body = {
        "consent_id": args.recording_consent,
        "purpose": "risk_review",
        "duration_seconds": 20,
        "content_type": "video/mp4",
    }
    status, payload, _ = client.call("POST", clip_path, {
        **clip_body, "consent_id": args.consent,
    }, idempotent(), expect=403)
    fail_code(payload, "VIDEO_CONSENT_MISSING", "clip with capture consent")

    status, payload, _ = client.call("POST", clip_path, {
        **clip_body, "duration_seconds": 90,
    }, idempotent(), expect=422)
    if payload.get("code") != "VALIDATION_FAILED":
        raise SystemExit(f"invalid clip duration not rejected: {payload}")

    status, payload, _ = client.call("POST", clip_path, clip_body, idempotent(), expect=201)
    clip = data(payload, "issue clip")
    if clip["status"] != "pending" or not clip["upload_url"].startswith("http"):
        raise SystemExit(f"unexpected clip issue: {clip}")
    if clip["upload_headers"].get("Content-Type") != "video/mp4":
        raise SystemExit(f"unexpected upload headers: {clip}")

    status, payload, _ = client.call("GET", f"/api/v1/student/ai/video-sessions/{session_id}")
    detail = data(payload, "session detail")
    if clip["clip_id"] not in {item["id"] for item in detail.get("clips", [])}:
        raise SystemExit(f"clip missing from session detail: {detail}")

    clip_id = clip["clip_id"]
    completion_path = f"{clip_path}/{clip_id}/completion"
    completion = {"byte_size": 1048576, "sha256": "ab" * 32}

    status, payload, _ = client.call("POST", completion_path, {
        **completion, "sha256": "not-hex",
    }, idempotent(), expect=422)
    if payload.get("code") != "VALIDATION_FAILED":
        raise SystemExit(f"invalid clip sha256 not rejected: {payload}")

    status, payload, _ = client.call("POST", f"{clip_path}/{uuid.uuid4()}/completion", {
        "byte_size": 1048576, "sha256": "ab" * 32,
    }, idempotent(), expect=404)
    if payload.get("code") != "NOT_FOUND":
        raise SystemExit(f"unknown clip not rejected: {payload}")

    status, payload, _ = client.call("POST", completion_path, completion, idempotent(), expect=200)
    completed = data(payload, "clip completion")
    if completed["status"] != "uploaded" or completed["byte_size"] != completion["byte_size"]:
        raise SystemExit(f"unexpected clip completion: {completed}")
    if completed["sha256"] != completion["sha256"] or not completed.get("uploaded_at"):
        raise SystemExit(f"clip completion missing integrity metadata: {completed}")

    status, payload, _ = client.call("POST", completion_path, completion, idempotent(), expect=200)
    replay_completed = data(payload, "clip completion replay")
    if replay_completed["status"] != "uploaded" or replay_completed["uploaded_at"] != completed["uploaded_at"]:
        raise SystemExit(f"completion replay not idempotent: {replay_completed}")

    status, payload, _ = client.call("POST", completion_path, {
        **completion, "byte_size": completion["byte_size"] + 1,
    }, idempotent(), expect=409)
    fail_code(payload, "VIDEO_CLIP_STATE_CONFLICT", "conflicting clip completion")

    callback_path = "/callbacks/v1/object-storage/video-clips"

    def clip_callback(payload, *, secret=None, timestamp=None, expect=200):
        raw = json.dumps(payload, ensure_ascii=False).encode("utf-8")
        stamp = int(time.time()) if timestamp is None else int(timestamp)
        header = sign_callback(secret or args.storage_secret, raw, stamp)
        return client.call("POST", callback_path, raw, {"X-Signature": header}, expect=expect)

    upload_event = {
        "tenant_id": args.tenant, "event": "upload.completed", "clip_id": clip_id,
        "object_key": clip["object_key"], "byte_size": completion["byte_size"],
        "sha256": completion["sha256"],
    }
    status, payload, _ = clip_callback(upload_event)
    replayed_upload = data(payload, "storage upload replay")
    if replayed_upload["status"] != "uploaded":
        raise SystemExit(f"storage upload replay changed state: {replayed_upload}")

    status, payload, _ = clip_callback({**upload_event, "object_key": clip["object_key"] + ".bak"}, expect=409)
    fail_code(payload, "VIDEO_CLIP_OBJECT_MISMATCH", "mismatched object key")

    status, payload, _ = client.call("GET", f"/api/v1/student/ai/video-sessions/{session_id}")
    detail = data(payload, "session detail after completion")
    uploaded = {item["id"]: item for item in detail.get("clips", [])}[clip_id]
    if uploaded["status"] != "uploaded" or uploaded["byte_size"] != completion["byte_size"]:
        raise SystemExit(f"clip status not advanced: {uploaded}")

    scan_event = {"tenant_id": args.tenant, "event": "scan.completed", "clip_id": clip_id, "scan_result": "clean"}
    status, payload, _ = clip_callback(scan_event)
    if data(payload, "storage scan")["status"] != "scanned":
        raise SystemExit(f"clip not scanned: {payload}")
    status, payload, _ = clip_callback(scan_event)
    if data(payload, "storage scan replay")["status"] != "scanned":
        raise SystemExit(f"scan replay not idempotent: {payload}")

    status, payload, _ = client.call("GET", f"/api/v1/student/ai/video-sessions/{session_id}")
    scanned = {item["id"]: item for item in data(payload, "session detail after scan").get("clips", [])}[clip_id]
    if scanned["status"] != "scanned" or not scanned.get("scanned_at"):
        raise SystemExit(f"clip scan state missing: {scanned}")

    status, payload, _ = clip_callback({**scan_event, "scan_result": "infected"})
    if data(payload, "storage scan escalation")["status"] != "blocked":
        raise SystemExit(f"infected clip not blocked: {payload}")
    status, payload, _ = clip_callback(scan_event, expect=409)
    fail_code(payload, "VIDEO_CLIP_STATE_CONFLICT", "blocked clip downgrade")

    status, payload, _ = clip_callback(scan_event, secret="wrong-secret", expect=401)
    fail_code(payload, "STORAGE_SIGNATURE_INVALID", "bad callback signature")
    status, payload, _ = clip_callback(scan_event, timestamp=int(time.time()) - 400, expect=401)
    fail_code(payload, "STORAGE_SIGNATURE_INVALID", "stale callback timestamp")

    status, payload, _ = client.call("POST", clip_path, clip_body, idempotent(), expect=201)
    pending_clip = data(payload, "issue pending clip")
    status, payload, _ = clip_callback({
        "tenant_id": args.tenant, "event": "scan.completed",
        "clip_id": pending_clip["clip_id"], "scan_result": "clean",
    }, expect=409)
    fail_code(payload, "VIDEO_CLIP_NOT_UPLOADED", "scan before upload")

    staff = Client(args.base)
    status, payload, _ = staff.call("POST", "/api/v1/auth/dev-sessions", {
        "terminal": "s3",
        "role": "psy_teacher",
        "name": "王老师",
        "tenant_id": args.tenant,
        "subject": "44444444-4444-4444-8444-444444444441",
    }, expect=201)
    data(payload, "staff login")

    list_path = f"/api/v1/staff/students/{args.student}/video-sessions"
    status, payload, _ = staff.call("GET", list_path, expect=422)
    if payload.get("code") != "VALIDATION_FAILED":
        raise SystemExit(f"staff read without reason not rejected: {payload}")

    status, payload, _ = staff.call("GET", list_path, None, {"X-Access-Reason": "case-review"}, expect=200)
    staff_page = data(payload, "staff session list")
    if session_id not in {item["id"] for item in staff_page["items"]}:
        raise SystemExit("staff list missing closed session")

    status, payload, _ = staff.call(
        "GET", f"/api/v1/staff/video-sessions/{session_id}/signals", None,
        {"X-Access-Reason": "case-review"}, expect=200)
    staff_review = data(payload, "staff signal review")
    if len(staff_review["signals"]) != 3 or staff_review["student_name"] != "林*":
        raise SystemExit(f"unexpected staff review: {staff_review}")
    if clip["clip_id"] not in {item["id"] for item in staff_review.get("clips", [])}:
        raise SystemExit("staff review missing clip metadata")

    status, payload, _ = client.call("POST", clip_path, clip_body, idempotent(), expect=201)
    play_clip = data(payload, "issue playback clip")
    play_id = play_clip["clip_id"]
    play_completion = {"byte_size": 2048, "sha256": "cd" * 32}
    status, payload, _ = client.call(
        "POST", f"{clip_path}/{play_id}/completion", play_completion, idempotent(), expect=200)
    data(payload, "playback clip completion")
    clip_callback({
        "tenant_id": args.tenant, "event": "upload.completed", "clip_id": play_id,
        "object_key": play_clip["object_key"], **play_completion,
    })
    clip_callback({
        "tenant_id": args.tenant, "event": "scan.completed", "clip_id": play_id, "scan_result": "clean",
    })

    staff_play_path = f"/api/v1/staff/video-clips/{play_id}/playback"
    status, payload, _ = staff.call(
        "GET", staff_play_path, None, {"X-Access-Reason": "case-review"}, expect=422)
    if payload.get("code") != "VALIDATION_FAILED":
        raise SystemExit(f"playback without approval not rejected: {payload}")
    status, payload, _ = staff.call("GET", staff_play_path, None, {
        "X-Access-Reason": "case-review", "X-Approval-Id": str(uuid.uuid4()),
    }, expect=403)
    fail_code(payload, "APPROVAL_INVALID", "staff playback with unknown approval")
    status, payload, _ = staff.call("GET", f"/api/v1/staff/video-clips/{clip_id}/playback", None, {
        "X-Access-Reason": "case-review", "X-Approval-Id": str(uuid.uuid4()),
    }, expect=409)
    fail_code(payload, "VIDEO_CLIP_BLOCKED", "playback of blocked clip")

    head_teacher = Client(args.base)
    status, payload, _ = head_teacher.call("POST", "/api/v1/auth/dev-sessions", {
        "terminal": "s3",
        "role": "head_teacher",
        "name": "李老师",
        "tenant_id": args.tenant,
        "org_ids": [args.class_id],
    }, expect=201)
    data(payload, "head teacher login")
    status, payload, _ = head_teacher.call(
        "GET", list_path, None, {"X-Access-Reason": "class-review"}, expect=200)
    data(payload, "class-scope session list")
    status, payload, _ = head_teacher.call(
        "GET", "/api/v1/staff/students/55555555-5555-4555-8555-555555555552/video-sessions",
        None, {"X-Access-Reason": "class-review"}, expect=200)
    data(payload, "classmate session list")

    counselor = Client(args.base)
    status, payload, _ = counselor.call("POST", "/api/v1/auth/dev-sessions", {
        "terminal": "s5",
        "role": "counselor",
        "name": "陈咨询师",
        "tenant_id": args.tenant,
        "subject": args.counselor_user,
    }, expect=201)
    data(payload, "counselor login")

    status, payload, _ = counselor.call(
        "GET", f"/api/v1/counselor/video-sessions/{session_id}/signals", None,
        {"X-Access-Reason": "service-review"}, expect=200)
    counselor_review = data(payload, "counselor signal review")
    if len(counselor_review["signals"]) != 3:
        raise SystemExit(f"unexpected counselor review: {counselor_review}")
    status, payload, _ = counselor.call(
        "GET", f"/api/v1/counselor/video-clips/{play_id}/playback", None, {
            "X-Access-Reason": "service-review", "X-Approval-Id": str(uuid.uuid4()),
        }, expect=403)
    fail_code(payload, "APPROVAL_INVALID", "counselor playback with unknown approval")

    outsider = Client(args.base)
    status, payload, _ = outsider.call("POST", "/api/v1/auth/dev-sessions", {
        "terminal": "s5",
        "role": "counselor",
        "name": "未授权咨询师",
        "tenant_id": args.tenant,
        "subject": "44444444-4444-4444-8444-444444444499",
    }, expect=201)
    data(payload, "outsider login")
    status, payload, _ = outsider.call(
        "GET", f"/api/v1/counselor/video-sessions/{session_id}/signals", None,
        {"X-Access-Reason": "unauthorized-probe"}, expect=404)
    if payload.get("code") != "NOT_FOUND":
        raise SystemExit(f"outsider counselor not rejected: {payload}")
    status, payload, _ = outsider.call(
        "GET", f"/api/v1/counselor/video-clips/{play_id}/playback", None,
        {"X-Access-Reason": "unauthorized-probe", "X-Approval-Id": str(uuid.uuid4())}, expect=404)
    if payload.get("code") != "NOT_FOUND":
        raise SystemExit(f"outsider playback not rejected: {payload}")

    status, payload, _ = client.call("POST", "/api/v1/student/ai/video-sessions", {
        "capture_mode": "off",
    }, idempotent(), expect=201)
    off = data(payload, "create off session")
    if off["capture"]["fps"] != 0:
        raise SystemExit(f"off capture policy: {off['capture']}")

    status, payload, _ = staff.call(
        "GET", f"/api/v1/staff/video-sessions/{off['video_session_id']}/signals", None,
        {"X-Access-Reason": "active-review"}, expect=409)
    fail_code(payload, "VIDEO_SESSION_ACTIVE", "staff read of active session")

    status, payload, _ = client.call(
        "POST", f"/api/v1/student/ai/video-sessions/{off['video_session_id']}/clips",
        clip_body, idempotent(), expect=409)
    fail_code(payload, "VIDEO_SESSION_NOT_ENDED", "clip on active session")

    status, payload, _ = client.call(
        "POST", f"/api/v1/student/ai/video-sessions/{off['video_session_id']}/signals",
        {"signals": signals[:1]}, idempotent(), expect=409)
    fail_code(payload, "VIDEO_CAPTURE_DISABLED", "signal with capture off")

    bad = {"signals": [dict(signals[0], feature="raw_frame")]}
    status, payload, _ = client.call(
        "POST", f"/api/v1/student/ai/video-sessions/{off['video_session_id']}/signals",
        bad, idempotent(), expect=422)
    if payload.get("code") != "VALIDATION_FAILED":
        raise SystemExit(f"invalid feature not rejected: {payload}")

    print(f"smoke-video: ok session={session_id}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
