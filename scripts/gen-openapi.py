#!/usr/bin/env python3
"""Generate contracts/openapi/tap.v1.yaml from docs/engineering/api-spec.md.

The markdown tables in api-spec.md are the endpoint index; this script adds the
shared envelope, security schemes, parameters and the core request/response
models. Run with --check in CI to detect drift.
"""

from __future__ import annotations

import argparse
import re
import sys
from pathlib import Path
from typing import Any

import yaml

ROOT = Path(__file__).resolve().parent.parent
SPEC = ROOT / "docs" / "engineering" / "api-spec.md"
OUT = ROOT / "contracts" / "openapi" / "tap.v1.yaml"

TAG_INFO = {
    "meta": ("认证与元数据", "登录、会话、枚举与版本，所有终端共用"),
    "s1-student": ("S1 学生端", "测评、AI 对话、求助、自助练习与成长记录"),
    "s2-parent": ("S2 家长端", "报告、授权、课程、预约与家校沟通"),
    "s3-staff": ("S3 教职工端", "班级看板、预警复核、个案处置与上报"),
    "s4a-school": ("S4a 校级管理端", "组织、账号、校本配置与校级驾驶舱"),
    "s4b-district": ("S4b 区级管理端", "区域驾驶舱、督办、上报与解密导出"),
    "s5-counselor": ("S5 咨询服务端", "接单、排班、履约、咨询记录与督导"),
    "s6-ops": ("S6 运营后台", "租户、内容、模型、值守、质控与审计"),
    "integrations": ("开放接口与回调", "教育云、医院、监管平台与消息回执"),
    "system": ("运行探针", "存活与就绪检查，供负载均衡与发布脚本使用"),
}

SECTION_TAGS = {
    "3.1": "meta",
    "3.2": "s1-student",
    "3.3": "s2-parent",
    "3.4": "s3-staff",
    "3.5": "s4a-school",
    "3.6": "s4b-district",
    "3.7": "s5-counselor",
    "3.8": "s6-ops",
    "6.2": "integrations",
}

SECTION_AUD = {
    "3.2": ["s1"],
    "3.3": ["s2"],
    "3.4": ["s3"],
    "3.5": ["s4a"],
    "3.6": ["s4b"],
    "3.7": ["s5"],
    "3.8": ["s6"],
}

TERMINALS = ["s1", "s2", "s3", "s4a", "s4b", "s5", "s6"]
ROLES = [
    "student", "class_monitor", "guardian", "head_teacher", "psy_teacher",
    "school_leader", "school_admin", "district_admin", "district_viewer",
    "counselor", "org_admin", "ops", "duty", "content_admin", "model_ops", "sys_admin",
]
DATA_SCOPES = ["self", "class", "school", "district", "org", "tenant", "platform"]

PUBLIC_META_PATHS = {"/meta/enums", "/meta/version"}
AUTH_ENTRY_PATHS = {
    "/auth/sms-codes", "/auth/sessions", "/auth/class-code/sessions",
    "/auth/demo-sessions", "/auth/wechat/sessions", "/auth/sso/sessions",
    "/auth/activations",
}

IMPLEMENTED = {
    ("GET", "/api/v1/meta/version"),
    ("GET", "/api/v1/meta/enums"),
    ("GET", "/api/v1/meta/permissions"),
    ("GET", "/api/v1/auth/session"),
    ("DELETE", "/api/v1/auth/session"),
    ("POST", "/api/v1/auth/dev-sessions"),
    ("POST", "/api/v1/auth/demo-sessions"),
    ("POST", "/api/v1/auth/class-code/sessions"),
    ("GET", "/api/v1/student/me"),
    ("GET", "/api/v1/student/consents"),
    ("GET", "/api/v1/student/assessment-tasks"),
    ("GET", "/api/v1/student/assessment-tasks/{taskId}"),
    ("POST", "/api/v1/student/assessment-tasks/{taskId}/sessions"),
    ("GET", "/api/v1/student/assessment-sessions/{sessionId}"),
    ("PATCH", "/api/v1/student/assessment-sessions/{sessionId}/answers"),
    ("POST", "/api/v1/student/assessment-sessions/{sessionId}/submissions"),
    ("GET", "/api/v1/student/assessment-sessions/{sessionId}/result"),
    ("GET", "/api/v1/student/ai/video-sessions"),
    ("POST", "/api/v1/student/ai/video-sessions"),
    ("GET", "/api/v1/student/ai/video-sessions/{id}"),
    ("POST", "/api/v1/student/ai/video-sessions/{id}/signals"),
    ("POST", "/api/v1/student/ai/video-sessions/{id}/closures"),
    ("GET", "/api/v1/student/ai/video-sessions/{id}/summary"),
    ("POST", "/api/v1/student/ai/video-sessions/{id}/clips"),
    ("POST", "/api/v1/student/ai/video-sessions/{id}/clips/{clipId}/completion"),
    ("GET", "/api/v1/staff/students/{studentId}/video-sessions"),
    ("GET", "/api/v1/staff/video-sessions/{id}/signals"),
    ("GET", "/api/v1/counselor/video-sessions/{id}/signals"),
    ("GET", "/api/v1/staff/video-clips/{clipId}/playback"),
    ("GET", "/api/v1/counselor/video-clips/{clipId}/playback"),
    ("POST", "/callbacks/v1/object-storage/video-clips"),
    ("GET", "/api/v1/staff/alerts"),
    ("GET", "/api/v1/staff/alerts/{id}"),
    ("POST", "/api/v1/staff/alerts/{id}/reviews"),
    ("GET", "/api/v1/staff/cases"),
    ("GET", "/api/v1/staff/cases/{id}"),
    ("POST", "/api/v1/staff/cases/{id}/transitions"),
    ("GET", "/api/v1/staff/dashboard/school"),
    ("GET", "/api/v1/school/alerts"),
    ("GET", "/api/v1/school/dashboard"),
    ("GET", "/healthz"),
    ("GET", "/readyz"),
}

EXTRA_QUERY_PARAMETERS = {
    ("GET", "/api/v1/student/consents"): [
        {
            "name": "consent_type",
            "in": "query",
            "required": False,
            "description": "按授权类型过滤",
            "schema": {
                "type": "string",
                "enum": [
                    "assessment", "ai_dialog", "counseling",
                    "data_export", "video_capture", "video_recording",
                ],
            },
        },
        {
            "name": "active_only",
            "in": "query",
            "required": False,
            "description": "仅返回当前有效的授权",
            "schema": {"type": "boolean"},
        },
    ],
}

PARAM_DESCRIPTIONS = {
    "id": "资源 ID",
    "taskId": "测评任务 ID",
    "sessionId": "作答或咨询会话 ID",
    "alertId": "预警 ID",
    "caseId": "个案 ID",
    "orderId": "咨询订单 ID",
    "studentId": "学生 ID",
    "reportId": "报告 ID",
    "contentId": "内容 ID",
    "assetId": "内容资产 ID",
    "instrumentId": "量表 ID",
    "consentId": "授权记录 ID",
    "programId": "练习包 ID",
    "courseId": "课程 ID",
    "orgId": "机构 ID",
    "key": "AI 能力键",
}

PATH_PARAMETER_NAMES = [
    "alertId", "caseId", "sessionId", "studentId", "taskId", "reportId", "orderId",
    "contentId", "consentId", "programId", "courseId", "orgId", "key", "id",
]


def parse_endpoint_tables(text: str) -> list[dict[str, Any]]:
    rows: list[dict[str, Any]] = []
    section: str | None = None
    in_table = False

    def flush() -> None:
        nonlocal in_table
        in_table = False

    for raw in text.splitlines():
        line = raw.strip()
        heading = re.match(r"^###?\s+([0-9]+\.[0-9]+)\b", line)
        if heading:
            section = heading.group(1)
            flush()
            continue
        if line.startswith("## ") or line.startswith("### "):
            section = None
            flush()
            continue
        if section not in SECTION_TAGS:
            continue
        if not line.startswith("|"):
            if in_table:
                flush()
            continue
        cells = [c.strip() for c in line.strip("|").split("|")]
        if not cells or set(cells[0]) <= set("-: "):
            in_table = True
            continue
        if cells[0] in ("方法", "Method"):
            in_table = True
            continue
        if len(cells) == 5:
            method, path, summary, feature, scope = cells
            auth = ""
        elif len(cells) == 4:
            method, path, summary, auth = cells
            feature, scope = "", ""
        else:
            continue
        method = method.strip().strip("`").upper()
        path = path.strip().strip("`")
        summary = summary.strip().strip("`")
        feature = feature.strip().strip("`")
        scope = scope.strip().replace("`", "").strip()
        auth = auth.strip().strip("`")
        if method not in ("GET", "POST", "PATCH", "PUT", "DELETE") or not path.startswith("/"):
            continue
        rows.append({
            "section": section,
            "method": method,
            "path": path,
            "summary": summary,
            "feature": feature,
            "scope": scope,
            "auth": auth,
        })
    return rows


def operation_id(method: str, path: str, used: set[str]) -> str:
    cleaned = re.sub(r"\{([^}]+)\}", r" by \1 ", path)
    words = re.findall(r"[A-Za-z0-9]+", cleaned)
    if words[:2] == ["api", "v1"]:
        words = words[2:]
    name = method.lower() + "".join(w[:1].upper() + w[1:] for w in words)
    candidate, suffix = name, 2
    while candidate in used:
        candidate = f"{name}{suffix}"
        suffix += 1
    used.add(candidate)
    return candidate


def envelope_of(schema: str) -> dict[str, Any]:
    return {
        "allOf": [
            {"$ref": "#/components/schemas/Envelope"},
            {
                "type": "object",
                "properties": {"data": {"$ref": f"#/components/schemas/{schema}"}},
                "required": ["data"],
            },
        ]
    }


def build_components() -> dict[str, Any]:
    schemas: dict[str, Any] = {
        "Envelope": {
            "type": "object",
            "description": "统一响应包装；HTTP 2xx 时 code 恒为 OK。",
            "required": ["code", "message", "data", "trace_id", "server_time"],
            "properties": {
                "code": {"type": "string", "examples": ["OK"]},
                "message": {"type": "string", "examples": ["success"]},
                "data": {"description": "业务数据；无返回体时为 null"},
                "trace_id": {"type": "string"},
                "server_time": {"type": "string", "format": "date-time"},
            },
        },
        "ErrorEnvelope": {
            "type": "object",
            "description": "统一错误包装；code 面向程序且不可变。",
            "required": ["code", "message", "data", "trace_id", "server_time"],
            "properties": {
                "code": {"type": "string", "examples": ["STATE_TRANSITION_INVALID"]},
                "message": {"type": "string"},
                "data": {},
                "trace_id": {"type": "string"},
                "server_time": {"type": "string", "format": "date-time"},
            },
        },
        "ValidationError": {
            "type": "object",
            "required": ["field", "code", "message"],
            "properties": {
                "field": {"type": "string"},
                "code": {"type": "string"},
                "message": {"type": "string"},
            },
        },
        "ValidationErrorEnvelope": {
            "allOf": [
                {"$ref": "#/components/schemas/ErrorEnvelope"},
                {
                    "type": "object",
                    "properties": {
                        "code": {"const": "VALIDATION_FAILED"},
                        "data": {
                            "type": "object",
                            "required": ["errors"],
                            "properties": {
                                "errors": {
                                    "type": "array",
                                    "items": {"$ref": "#/components/schemas/ValidationError"},
                                }
                            },
                        },
                    },
                },
            ]
        },
        "GenericObject": {
            "type": "object",
            "description": "P1 占位；字段随 P2 纵向切片按领域补齐。",
            "additionalProperties": True,
        },
        "JobAccepted": {
            "type": "object",
            "required": ["job_id", "status", "poll_url"],
            "properties": {
                "job_id": {"type": "string", "format": "uuid"},
                "status": {"type": "string", "enum": ["queued"]},
                "poll_url": {"type": "string"},
            },
        },
        "DevSessionRequest": {
            "type": "object",
            "description": "仅 dev/test 环境开启，用于联调；生产环境返回 404。",
            "required": ["terminal", "role"],
            "properties": {
                "terminal": {"type": "string", "enum": TERMINALS},
                "role": {"type": "string", "enum": ROLES},
                "subject": {"type": "string", "maxLength": 64},
                "name": {"type": "string", "maxLength": 64},
                "tenant_id": {"type": "string", "format": "uuid"},
                "org_ids": {"type": "array", "items": {"type": "string", "format": "uuid"}},
                "scope": {"type": "string", "enum": DATA_SCOPES},
                "ttl_seconds": {"type": "integer", "minimum": 60, "maximum": 86400},
            },
        },
        "DevSessionResponse": {
            "type": "object",
            "required": ["session_token", "expires_at", "terminal", "role", "scope"],
            "properties": {
                "session_token": {"type": "string"},
                "expires_at": {"type": "string", "format": "date-time"},
                "terminal": {"type": "string"},
                "role": {"type": "string"},
                "scope": {"type": "string"},
            },
        },
        "DemoSessionRequest": {
            "type": "object",
            "description": "仅 DEMO_MODE 开启时可用，必须携带 X-Demo-Key。",
            "required": ["persona"],
            "properties": {
                "persona": {"type": "string", "enum": ["s3-psy", "s3-head", "s4a-leader"]},
            },
        },
        "DemoSessionResponse": {
            "type": "object",
            "required": ["persona", "expires_at", "terminal", "role", "scope", "display_name", "tenant_id"],
            "properties": {
                "persona": {"type": "string"},
                "session_token": {"type": "string"},
                "expires_at": {"type": "string", "format": "date-time"},
                "terminal": {"type": "string"},
                "role": {"type": "string"},
                "scope": {"type": "string", "enum": DATA_SCOPES},
                "display_name": {"type": "string"},
                "tenant_id": {"type": "string", "format": "uuid"},
            },
        },
        "ClassCodeSessionRequest": {
            "type": "object",
            "required": ["school_code", "class_code", "student_name"],
            "properties": {
                "school_code": {"type": "string", "maxLength": 32},
                "class_code": {"type": "string", "maxLength": 32},
                "student_name": {"type": "string", "maxLength": 32},
                "device_fingerprint": {"type": "string", "maxLength": 128},
                "task_id": {"type": "string", "format": "uuid"},
            },
        },
        "ClassCodeSessionResponse": {
            "type": "object",
            "required": ["session_token", "expires_at", "student", "task"],
            "properties": {
                "session_token": {"type": "string"},
                "expires_at": {"type": "string", "format": "date-time"},
                "student": {
                    "type": "object",
                    "required": ["id", "display_name", "class_name"],
                    "properties": {
                        "id": {"type": "string", "format": "uuid"},
                        "display_name": {"type": "string"},
                        "class_name": {"type": "string"},
                    },
                },
                "task": {
                    "type": "object",
                    "required": ["id", "status", "deadline"],
                    "properties": {
                        "id": {"type": "string", "format": "uuid"},
                        "status": {"type": "string", "enum": ["scheduled", "in_progress"]},
                        "deadline": {"type": "string", "format": "date-time"},
                    },
                },
            },
        },
        "AnswerBatchRequest": {
            "type": "object",
            "required": ["answers", "client_seq"],
            "properties": {
                "answers": {
                    "type": "array",
                    "items": {
                        "type": "object",
                        "required": ["item_id", "value"],
                        "properties": {
                            "item_id": {"type": "string", "format": "uuid"},
                            "value": {
                                "oneOf": [
                                    {"type": "integer"},
                                    {"type": "array", "items": {"type": "integer"}},
                                    {"type": "string"},
                                ]
                            },
                        },
                    },
                },
                "client_seq": {"type": "integer", "minimum": 0},
            },
        },
        "AnswerBatchResponse": {
            "type": "object",
            "required": ["saved", "client_seq", "saved_at"],
            "properties": {
                "saved": {"type": "integer"},
                "answered": {"type": "integer"},
                "total": {"type": "integer"},
                "client_seq": {"type": "integer"},
                "saved_at": {"type": "string", "format": "date-time"},
            },
        },
        "AssessmentSubmissionRequest": {
            "type": "object",
            "required": ["submitted_at", "duration_seconds", "client_seq"],
            "properties": {
                "submitted_at": {"type": "string", "format": "date-time"},
                "duration_seconds": {"type": "integer", "minimum": 0},
                "client_seq": {"type": "integer", "minimum": 0},
            },
        },
        "AssessmentSubmissionResponse": {
            "type": "object",
            "required": ["session_id", "status", "result_id", "result_url", "total_score", "risk_level"],
            "properties": {
                "session_id": {"type": "string", "format": "uuid"},
                "status": {"type": "string", "enum": ["scored"]},
                "result_id": {"type": "string", "format": "uuid"},
                "result_url": {"type": "string"},
                "total_score": {"type": "number"},
                "risk_level": {"type": "string", "enum": ["green", "yellow", "orange", "red"]},
                "alert_id": {"type": ["string", "null"], "format": "uuid"},
                "alert_level": {"type": ["string", "null"], "enum": ["yellow", "orange", "red"]},
                "estimated_ready_at": {"type": "string", "format": "date-time"},
            },
        },
        "AIChatMessageRequest": {
            "type": "object",
            "required": ["content", "input_type", "client_message_id"],
            "properties": {
                "content": {"type": "string", "maxLength": 4000},
                "input_type": {"type": "string", "enum": ["text", "voice"]},
                "client_message_id": {"type": "string", "maxLength": 64},
                "attachments": {"type": "array", "items": {"type": "string"}},
            },
        },
        "HelpRequestCreate": {
            "type": "object",
            "required": ["source", "scene"],
            "properties": {
                "source": {"type": "string", "enum": ["panic_button", "ai_handoff", "teacher"]},
                "scene": {"type": "string", "enum": ["self_harm", "violence", "abuse", "panic", "other"]},
                "message": {"type": "string", "maxLength": 2000},
                "contact_preference": {"type": "string", "enum": ["call", "sms", "none"]},
                "location_hint": {"type": "string", "maxLength": 128},
                "anonymous": {"type": "boolean", "default": False},
            },
        },
        "HelpRequestResponse": {
            "type": "object",
            "required": ["help_request_id", "alert_id", "level", "status", "sla_due_at", "next_step"],
            "properties": {
                "help_request_id": {"type": "string", "format": "uuid"},
                "alert_id": {"type": "string", "format": "uuid"},
                "level": {"type": "string", "enum": ["orange", "red"]},
                "status": {"type": "string", "enum": ["pending_review", "escalated"]},
                "sla_due_at": {"type": "string", "format": "date-time"},
                "next_step": {"type": "string"},
                "hotline": {"type": "string"},
            },
        },
        "AlertReviewRequest": {
            "type": "object",
            "required": ["decision", "reason"],
            "properties": {
                "decision": {"type": "string", "enum": ["exclude", "confirm", "escalate"]},
                "disposition": {"type": "string", "enum": ["self_help", "refer_org", "refer_medical", "follow_up"]},
                "reason": {"type": "string", "minLength": 4, "maxLength": 1000},
                "evidence_refs": {"type": "array", "items": {"type": "string"}},
                "assignee_id": {"type": "string", "format": "uuid"},
            },
        },
        "AlertReviewResponse": {
            "type": "object",
            "required": ["alert_id", "status", "version"],
            "properties": {
                "alert_id": {"type": "string", "format": "uuid"},
                "case_id": {"type": ["string", "null"], "format": "uuid"},
                "status": {"type": "string", "enum": ["excluded", "confirmed", "escalated"]},
                "version": {"type": "integer", "minimum": 1},
                "allowed_actions": {"type": "array", "items": {"type": "string"}},
            },
        },
        "CaseTransitionRequest": {
            "type": "object",
            "required": ["action", "to_status", "reason"],
            "properties": {
                "action": {"type": "string"},
                "to_status": {"type": "string", "enum": ["self_help", "retest", "referred_org", "referred_medical", "serving", "follow_up", "closed"]},
                "reason": {"type": "string", "minLength": 4, "maxLength": 1000},
                "referral": {
                    "type": "object",
                    "properties": {
                        "target_type": {"type": "string", "enum": ["org", "medical"]},
                        "org_id": {"type": "string", "format": "uuid"},
                        "urgency": {"type": "string", "enum": ["normal", "high", "urgent"]},
                        "consent_id": {"type": "string", "format": "uuid"},
                    },
                },
            },
        },
        "CaseTransitionResponse": {
            "type": "object",
            "required": ["case_id", "status", "version", "allowed_actions"],
            "properties": {
                "case_id": {"type": "string", "format": "uuid"},
                "status": {"type": "string"},
                "version": {"type": "integer", "minimum": 1},
                "allowed_actions": {"type": "array", "items": {"type": "string"}},
                "referral_id": {"type": "string", "format": "uuid"},
            },
        },
        "OrderAcceptanceRequest": {
            "type": "object",
            "required": ["availability_id", "first_appointment_at", "mode"],
            "properties": {
                "availability_id": {"type": "string", "format": "uuid"},
                "first_appointment_at": {"type": "string", "format": "date-time"},
                "mode": {"type": "string", "enum": ["in_person", "video", "phone", "text"]},
                "note": {"type": "string", "maxLength": 500},
            },
        },
        "OrderAcceptanceResponse": {
            "type": "object",
            "required": ["order_id", "status", "counselor_id", "appointment"],
            "properties": {
                "order_id": {"type": "string", "format": "uuid"},
                "status": {"type": "string", "enum": ["pending_first_visit"]},
                "counselor_id": {"type": "string", "format": "uuid"},
                "appointment": {
                    "type": "object",
                    "properties": {
                        "id": {"type": "string", "format": "uuid"},
                        "scheduled_at": {"type": "string", "format": "date-time"},
                        "duration_minutes": {"type": "integer"},
                        "mode": {"type": "string"},
                    },
                },
            },
        },
        "SessionNoteRequest": {
            "type": "object",
            "required": ["note_type", "content"],
            "properties": {
                "note_type": {"type": "string", "enum": ["soap", "dap", "free"]},
                "content": {"type": "object", "additionalProperties": {"type": "string"}},
                "risk": {
                    "type": "object",
                    "properties": {
                        "level": {"type": "string", "enum": ["green", "yellow", "orange", "red"]},
                        "signals": {"type": "array", "items": {"type": "string"}},
                        "action": {"type": "string"},
                    },
                },
                "attachments": {"type": "array", "items": {"type": "string"}},
            },
        },
        "SessionNoteResponse": {
            "type": "object",
            "required": ["note_id", "risk_level", "created_at"],
            "properties": {
                "note_id": {"type": "string", "format": "uuid"},
                "dek_id": {"type": "string", "format": "uuid"},
                "risk_level": {"type": "string", "enum": ["green", "yellow", "orange", "red"]},
                "created_at": {"type": "string", "format": "date-time"},
            },
        },
        "DistrictExportRequest": {
            "type": "object",
            "required": ["resource", "format", "purpose", "recipient", "encryption"],
            "properties": {
                "resource": {"type": "string", "examples": ["assessment_result"]},
                "filters": {
                    "type": "object",
                    "properties": {
                        "school_ids": {"type": "array", "items": {"type": "string", "format": "uuid"}},
                        "period": {
                            "type": "object",
                            "properties": {
                                "from": {"type": "string", "format": "date"},
                                "to": {"type": "string", "format": "date"},
                            },
                        },
                        "risk_levels": {"type": "array", "items": {"type": "string"}},
                    },
                },
                "format": {"type": "string", "enum": ["csv", "xlsx", "json"]},
                "purpose": {"type": "string", "maxLength": 500},
                "recipient": {"type": "string", "maxLength": 128},
                "encryption": {"type": "string", "enum": ["district_envelope"]},
            },
        },
    }

    for name in [
        "DevSessionResponse", "DemoSessionResponse", "ClassCodeSessionResponse", "AnswerBatchResponse",
        "AssessmentSubmissionResponse", "HelpRequestResponse", "AlertReviewResponse",
        "CaseTransitionResponse", "OrderAcceptanceResponse", "SessionNoteResponse", "JobAccepted",
    ]:
        schemas[f"{name}Envelope"] = envelope_of(name)

    parameters = {
        "Limit": {
            "name": "limit", "in": "query", "required": False,
            "schema": {"type": "integer", "minimum": 1, "maximum": 100, "default": 20},
        },
        "Cursor": {
            "name": "cursor", "in": "query", "required": False,
            "schema": {"type": "string", "maxLength": 512},
            "description": "不透明游标，按 created_at DESC, id DESC 排序",
        },
        "IdempotencyKey": {
            "name": "Idempotency-Key", "in": "header", "required": True,
            "schema": {"type": "string", "format": "uuid"},
            "description": "副作用请求必填；24 小时内同键同体返回首次结果",
        },
        "IfMatch": {
            "name": "If-Match", "in": "header", "required": True,
            "schema": {"type": "string"},
            "description": "乐观锁版本，例如 \"3\"；冲突返回 409 CONFLICT_VERSION",
        },
        "AccessReason": {
            "name": "X-Access-Reason", "in": "header", "required": True,
            "schema": {"type": "string", "minLength": 8, "maxLength": 200},
            "description": "读取 L3/L4 数据必须填写，写入审计",
        },
        "ApprovalId": {
            "name": "X-Approval-Id", "in": "header", "required": True,
            "schema": {"type": "string", "format": "uuid"},
            "description": "审批或危机破例记录 ID，单次有效",
        },
    }

    security_schemes: dict[str, Any] = {
        "bearerAuth": {
            "type": "http", "scheme": "bearer", "bearerFormat": "JWT",
            "description": "APP 或服务端调用；aud 必须与终端一致",
        },
    }
    for code in TERMINALS:
        security_schemes[f"{code}Session"] = {
            "type": "apiKey", "in": "cookie", "name": f"tap_{code}_session",
            "description": f"{code.upper()} 终端会话 Cookie（HttpOnly）",
        }
    security_schemes["openApiKey"] = {
        "type": "apiKey", "in": "header", "name": "X-Api-Key",
        "description": "开放接口 API Key；mTLS 由边缘网关终结",
    }
    security_schemes["callbackHmac"] = {
        "type": "apiKey", "in": "header", "name": "X-Signature",
        "description": "HMAC-SHA256 签名：t=<unix>,v1=<hex>",
    }
    security_schemes["wechatSignature"] = {
        "type": "apiKey", "in": "header", "name": "X-Wechat-Signature",
        "description": "微信回调签名校验",
    }

    return {
        "schemas": schemas,
        "parameters": parameters,
        "securitySchemes": security_schemes,
    }


ERROR_RESPONSES = {
    "400": ("BAD_REQUEST", "请求格式错误"),
    "401": ("UNAUTHENTICATED", "未登录或会话失效"),
    "403": ("FORBIDDEN", "无功能权限或超出数据范围"),
    "404": ("NOT_FOUND", "资源不存在或无权可见"),
    "409": ("CONFLICT_VERSION", "版本冲突或状态不允许"),
    "413": ("PAYLOAD_TOO_LARGE", "请求体超出限制"),
    "422": ("VALIDATION_FAILED", "字段校验失败"),
    "429": ("RATE_LIMITED", "触发限流"),
    "500": ("INTERNAL", "服务内部错误"),
}


def error_responses(include_auth: bool) -> dict[str, Any]:
    out: dict[str, Any] = {}
    for status, (code, description) in ERROR_RESPONSES.items():
        if not include_auth and status in ("401", "403"):
            continue
        schema = "ValidationErrorEnvelope" if status == "422" else "ErrorEnvelope"
        out[status] = {
            "description": f"{description}（{code}）",
            "content": {"application/json": {"schema": {"$ref": f"#/components/schemas/{schema}"}}},
        }
    return out


def list_like(summary: str) -> bool:
    return any(word in summary for word in ("列表", "队列", "检索", "趋势", "总览", "记录"))


def needs_access_reason(path: str, method: str) -> bool:
    prefixes = (
        "/staff/students", "/staff/cases", "/staff/video-sessions",
        "/counselor/sessions", "/counselor/video-sessions",
        "/district/events", "/ops/audit-logs", "/ops/session-clips",
    )
    return path.startswith(prefixes)


def needs_approval(path: str, method: str) -> bool:
    if path.startswith("/ops/session-clips/"):
        return True
    if path.startswith("/counselor/sessions/"):
        return True
    return method == "GET" and "/exports/" in path


def body_for(section: str, method: str, path: str) -> tuple[str, str, str, str] | None:
    """Return (request_schema, success_status, response_schema, description)."""
    if not section.startswith("3."):
        return None
    contracts = {
        ("POST", "/auth/class-code/sessions"): ("ClassCodeSessionRequest", "200", "ClassCodeSessionResponse", "班级码零注册登录"),
        ("POST", "/auth/demo-sessions"): ("DemoSessionRequest", "201", "DemoSessionResponse", "演示 persona 会话"),
        ("PATCH", "/student/assessment-sessions/{sessionId}/answers"): ("AnswerBatchRequest", "200", "AnswerBatchResponse", "批量保存答案"),
        ("POST", "/student/assessment-sessions/{sessionId}/submissions"): ("AssessmentSubmissionRequest", "202", "AssessmentSubmissionResponse", "提交作答并同步计分"),
        ("POST", "/student/ai/conversations/{id}/messages"): ("AIChatMessageRequest", "200", "", "发送消息，返回 SSE 流"),
        ("POST", "/student/help-requests"): ("HelpRequestCreate", "202", "HelpRequestResponse", "一键求助并生成预警"),
        ("POST", "/staff/alerts/{id}/reviews"): ("AlertReviewRequest", "200", "AlertReviewResponse", "预警复核"),
        ("POST", "/staff/cases/{id}/transitions"): ("CaseTransitionRequest", "200", "CaseTransitionResponse", "个案状态流转"),
        ("POST", "/counselor/orders/{id}/acceptances"): ("OrderAcceptanceRequest", "200", "OrderAcceptanceResponse", "咨询师接单"),
        ("POST", "/counselor/sessions/{id}/notes"): ("SessionNoteRequest", "201", "SessionNoteResponse", "写入加密咨询记录"),
        ("POST", "/district/exports"): ("DistrictExportRequest", "202", "JobAccepted", "申请区县解密导出"),
    }
    return contracts.get((method, path))


def response_schema_for(status: str, schema_name: str) -> dict[str, Any]:
    if status == "202" and not schema_name:
        schema_name = "JobAccepted"
    ref = f"#/components/schemas/{schema_name}Envelope" if schema_name else "#/components/schemas/Envelope"
    return {"$ref": ref}


def build_document() -> dict[str, Any]:
    rows = parse_endpoint_tables(SPEC.read_text(encoding="utf-8"))
    if not rows:
        raise SystemExit("no endpoint tables parsed from api-spec.md")

    components = build_components()
    paths: dict[str, Any] = {}
    used_ids: set[str] = set()

    for row in rows:
        section, method = row["section"], row["method"]
        rel_path = row["path"].strip()
        full_path = rel_path if rel_path.startswith("/open/") or rel_path.startswith("/callbacks/") else "/api/v1" + rel_path

        if section == "6.2":
            aud: list[str] = []
            security: list[dict[str, list[str]]] = []
            if "API Key" in row["auth"]:
                security = [{"openApiKey": []}]
            elif "微信" in row["auth"]:
                security = [{"wechatSignature": []}]
            elif "签名" in row["auth"]:
                security = [{"callbackHmac": []}]
        elif section == "3.1":
            aud = TERMINALS
            if rel_path in PUBLIC_META_PATHS or rel_path in AUTH_ENTRY_PATHS:
                security = []
            else:
                security = [{f"{code}Session": []} for code in TERMINALS] + [{"bearerAuth": []}]
        else:
            aud = SECTION_AUD.get(section, [])
            security = [{f"{code}Session": []} for code in aud] + [{"bearerAuth": []}]

        parameters: list[dict[str, Any]] = list(EXTRA_QUERY_PARAMETERS.get((method, full_path), []))
        for name in re.findall(r"\{([^}]+)\}", rel_path):
            parameters.append({
                "name": name,
                "in": "path",
                "required": True,
                "schema": {"type": "string"},
                "description": PARAM_DESCRIPTIONS.get(name, "路径参数"),
            })

        if method == "GET" and list_like(row["summary"]):
            parameters.append({"$ref": "#/components/parameters/Limit"})
            parameters.append({"$ref": "#/components/parameters/Cursor"})
        state_change = method in ("PATCH", "PUT", "DELETE") or (
            method == "POST" and rel_path.endswith(("/transitions", "/reviews", "/acceptances"))
        )
        if state_change and full_path != "/api/v1/auth/session" and not rel_path.endswith("/answers"):
            parameters.append({"$ref": "#/components/parameters/IfMatch"})
        if method == "POST" and full_path != "/api/v1/auth/dev-sessions" and rel_path not in AUTH_ENTRY_PATHS:
            parameters.append({"$ref": "#/components/parameters/IdempotencyKey"})
        if needs_access_reason(rel_path, method):
            parameters.append({"$ref": "#/components/parameters/AccessReason"})
        if needs_approval(rel_path, method):
            parameters.append({"$ref": "#/components/parameters/ApprovalId"})

        contract = body_for(section, method, rel_path)
        request_body = None
        success_status = "200"
        response_schema = ""
        if contract:
            request_schema, success_status, response_schema, description = contract
            request_body = {
                "required": True,
                "description": description,
                "content": {"application/json": {"schema": {"$ref": f"#/components/schemas/{request_schema}"}}},
            }
        elif method in ("POST", "PATCH", "PUT"):
            request_body = {
                "required": True,
                "content": {"application/json": {"schema": {"$ref": "#/components/schemas/GenericObject"}}},
            }
            if method == "POST":
                last = rel_path.rstrip("/").split("/")[-1]
                actions = (
                    "sessions", "reviews", "transitions", "approvals", "acknowledgements", "escalations",
                    "responses", "rotations", "canaries", "rollbacks", "publishes", "offlines", "urges",
                    "closures", "completions", "checkins", "read-events", "messages", "replies", "assignments",
                    "meetings", "referrals", "follow-ups", "notes", "signatures", "revocations", "acceptances",
                    "declines", "validations", "enrollments", "progress", "submissions", "returns",
                )
                if not last.startswith("{") and last not in actions:
                    success_status = "201"
                if last in ("exports", "imports", "sync-jobs", "evaluations"):
                    success_status = "202"

        if rel_path.endswith("/messages") and rel_path.startswith("/student/ai/conversations/"):
            success_response = {
                "description": "SSE 事件流：meta → delta* → risk* → done",
                "content": {"text/event-stream": {"schema": {"type": "string"}}},
            }
        else:
            success_response = {
                "description": "成功",
                "content": {"application/json": {"schema": response_schema_for(success_status, response_schema)}},
            }

        responses: dict[str, Any] = {success_status: success_response}
        responses.update(error_responses(include_auth=bool(security)))

        operation: dict[str, Any] = {
            "tags": [SECTION_TAGS[section]],
            "summary": row["summary"],
            "operationId": operation_id(method, full_path, used_ids),
            "security": security,
            "responses": responses,
        }
        if parameters:
            operation["parameters"] = parameters
        if request_body:
            operation["requestBody"] = request_body
        if row["feature"]:
            operation["x-tap-function"] = row["feature"]
        if row["scope"]:
            operation["x-tap-data-scope"] = row["scope"]
        if aud:
            operation["x-tap-aud"] = list(aud)
        operation["x-tap-status"] = "implemented" if (method, full_path) in IMPLEMENTED else "planned"
        if rel_path.endswith("/messages") and rel_path.startswith("/student/ai/conversations/"):
            operation["x-tap-sse"] = True

        path_item = paths.setdefault(full_path, {})
        path_item[method.lower()] = operation

    paths["/healthz"] = {
        "get": {
            "tags": ["system"],
            "summary": "存活检查",
            "operationId": "getHealthz",
            "security": [],
            "responses": {"200": {"description": "进程存活"}},
            "x-tap-status": "implemented",
        }
    }
    paths["/readyz"] = {
        "get": {
            "tags": ["system"],
            "summary": "就绪检查（数据库与迁移）",
            "operationId": "getReadyz",
            "security": [],
            "responses": {
                "200": {"description": "依赖就绪"},
                "503": {"description": "数据库未配置、不可达或迁移未应用"},
            },
            "x-tap-status": "implemented",
        }
    }
    paths["/api/v1/auth/dev-sessions"] = {
        "post": {
            "tags": ["meta"],
            "summary": "签发开发联调会话（仅 dev/test）",
            "description": "生产环境或 AUTH_DEV_SESSIONS=false 时返回 404。",
            "operationId": "postAuthDevSessions",
            "security": [],
            "requestBody": {
                "required": True,
                "content": {"application/json": {"schema": {"$ref": "#/components/schemas/DevSessionRequest"}}},
            },
            "responses": {
                "201": {
                    "description": "会话已签发，同时写入终端 Cookie",
                    "content": {"application/json": {"schema": {"$ref": "#/components/schemas/DevSessionResponseEnvelope"}}},
                },
                "404": {"description": "开发会话未开启"},
                "422": {"description": "字段校验失败"},
            },
            "x-tap-status": "implemented",
        }
    }

    tags = [{"name": name, "description": desc} for name, (_, desc) in TAG_INFO.items()]

    return {
        "openapi": "3.1.0",
        "info": {
            "title": "TAP 心理援助系统 API",
            "version": "1.0.0",
            "description": (
                "接口语义以 docs/engineering/api-spec.md 为准，本文件约束字段、枚举与错误码。\n\n"
                "- 基址 `/api/v1`，传输 HTTPS + JSON；AI 对话使用 SSE。\n"
                "- 每个终端独立 Cookie 与 `aud`；租户由服务端从会话派生。\n"
                "- 副作用请求携带 `Idempotency-Key`；可变资源使用 `ETag` + `If-Match`。\n"
                "- `x-tap-status` 标记实现进度：implemented 为 P1 已有路由，planned 随 P2 起补齐。"
            ),
            "contact": {"name": "Noopsy 项目组"},
            "license": {"name": "Proprietary", "identifier": "LicenseRef-Proprietary"},
        },
        "servers": [
            {"url": "https://noopsy-dev.fornai.im", "description": "测试环境"},
            {"url": "http://127.0.0.1:9200", "description": "本地 API"},
        ],
        "tags": tags,
        "paths": paths,
        "components": components,
    }


def validate(document: dict[str, Any]) -> None:
    schemas = document["components"]["schemas"]
    parameters = document["components"]["parameters"]
    problems: list[str] = []

    def check_refs(node: Any, trail: str) -> None:
        if isinstance(node, dict):
            ref = node.get("$ref")
            if ref:
                if ref.startswith("#/components/schemas/"):
                    if ref.rsplit("/", 1)[-1] not in schemas:
                        problems.append(f"{trail}: missing schema {ref}")
                elif ref.startswith("#/components/parameters/"):
                    if ref.rsplit("/", 1)[-1] not in parameters:
                        problems.append(f"{trail}: missing parameter {ref}")
                else:
                    problems.append(f"{trail}: unsupported ref {ref}")
            for key, value in node.items():
                check_refs(value, f"{trail}.{key}")
        elif isinstance(node, list):
            for index, value in enumerate(node):
                check_refs(value, f"{trail}[{index}]")

    check_refs(document, "$")

    operation_ids: set[str] = set()
    for path, item in document["paths"].items():
        placeholders = set(re.findall(r"\{([^}]+)\}", path))
        for method, operation in item.items():
            op_id = operation["operationId"]
            if op_id in operation_ids:
                problems.append(f"{path} {method}: duplicate operationId {op_id}")
            operation_ids.add(op_id)
            declared = set()
            for parameter in operation.get("parameters", []):
                if "$ref" in parameter:
                    name = parameters[parameter["$ref"].rsplit("/", 1)[-1]]["name"]
                else:
                    name = parameter["name"]
                if parameter.get("in", "path") == "path":
                    declared.add(name)
            missing = placeholders - declared
            if missing:
                problems.append(f"{path} {method}: undeclared path params {sorted(missing)}")
        if not any(key in item for key in ("get", "post", "put", "patch", "delete")):
            problems.append(f"{path}: no operations")

    if problems:
        raise SystemExit("OpenAPI validation failed:\n- " + "\n- ".join(problems))


class NoAliasDumper(yaml.SafeDumper):
    def ignore_aliases(self, data: Any) -> bool:
        return True


def _str_presenter(dumper: yaml.SafeDumper, data: str) -> yaml.Node:
    if "\n" in data:
        return dumper.represent_scalar("tag:yaml.org,2002:str", data, style="|")
    return dumper.represent_scalar("tag:yaml.org,2002:str", data)


NoAliasDumper.add_representer(str, _str_presenter)


def dump_yaml(document: dict[str, Any]) -> str:
    return yaml.dump(document, Dumper=NoAliasDumper, allow_unicode=True, sort_keys=False, width=120)


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--check", action="store_true", help="fail if the committed file differs")
    args = parser.parse_args()

    document = build_document()
    validate(document)
    body = (
        "# Generated by scripts/gen-openapi.py from docs/engineering/api-spec.md.\n"
        "# Do not edit by hand; update the spec or the generator and rerun.\n"
        + dump_yaml(document)
    )

    if args.check:
        if not OUT.exists():
            print(f"{OUT} is missing", file=sys.stderr)
            return 1
        if OUT.read_text(encoding="utf-8") != body:
            print(f"{OUT} is out of date; run scripts/gen-openapi.sh", file=sys.stderr)
            return 1
        print("openapi: up to date")
        return 0

    OUT.parent.mkdir(parents=True, exist_ok=True)
    OUT.write_text(body, encoding="utf-8")
    ops = sum(len(item) for item in document["paths"].values())
    print(f"wrote {OUT.relative_to(ROOT)}: {len(document['paths'])} paths, {ops} operations")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
