-- Reset the synthetic demo tenant to the state produced by scripts/seed-dev.sql.
-- Run through scripts/demo-reset.sh so the seed is re-applied afterwards.
\set ON_ERROR_STOP on

BEGIN;

-- Append-only history tables reject DELETE. Disable only their guard trigger
-- inside this transaction; the seed re-inserts the canonical history rows.
ALTER TABLE app.case_action DISABLE TRIGGER trg_append_only;
ALTER TABLE app.alert_event DISABLE TRIGGER trg_append_only;
ALTER TABLE app.session_note DISABLE TRIGGER trg_append_only;
ALTER TABLE app.ai_message DISABLE TRIGGER trg_append_only;

-- Service orders and their dependent records.
DELETE FROM app.session_note WHERE tenant_id = :'tenant_id';
DELETE FROM app.supervision_record WHERE tenant_id = :'tenant_id';
DELETE FROM app.service_metering WHERE tenant_id = :'tenant_id';
DELETE FROM app.follow_up WHERE tenant_id = :'tenant_id';
DELETE FROM app.complaint WHERE tenant_id = :'tenant_id';
DELETE FROM app.quality_review WHERE tenant_id = :'tenant_id';
DELETE FROM app.service_session WHERE tenant_id = :'tenant_id';
DELETE FROM app.appointment WHERE tenant_id = :'tenant_id';
DELETE FROM app.service_order WHERE tenant_id = :'tenant_id';

-- Alert and case graph. Clear the delayed alert -> case reference first.
DELETE FROM app.crisis_event WHERE tenant_id = :'tenant_id';
DELETE FROM app.case_referral WHERE tenant_id = :'tenant_id';
DELETE FROM app.case_meeting WHERE tenant_id = :'tenant_id';
DELETE FROM app.case_action WHERE tenant_id = :'tenant_id';
UPDATE app.alert SET current_case_id = NULL WHERE tenant_id = :'tenant_id';
DELETE FROM app.case_file WHERE tenant_id = :'tenant_id';
DELETE FROM app.duty_escalation WHERE tenant_id = :'tenant_id';
DELETE FROM app.help_request WHERE tenant_id = :'tenant_id';
DELETE FROM app.teacher_report WHERE tenant_id = :'tenant_id';
DELETE FROM app.alert_event WHERE tenant_id = :'tenant_id';
DELETE FROM app.alert WHERE tenant_id = :'tenant_id';

-- Assessment attempts and derived state.
DELETE FROM app.assessment_answer WHERE tenant_id = :'tenant_id';
DELETE FROM app.assessment_result WHERE tenant_id = :'tenant_id';
DELETE FROM app.assessment_session WHERE tenant_id = :'tenant_id';
DELETE FROM app.assessment_task_target WHERE tenant_id = :'tenant_id';
DELETE FROM app.student_profile WHERE tenant_id = :'tenant_id';
DELETE FROM app.student_event WHERE tenant_id = :'tenant_id';
DELETE FROM app.outbox_event WHERE tenant_id = :'tenant_id';

-- Video sessions and AI conversations created during a demo run.
DELETE FROM app.video_session WHERE tenant_id = :'tenant_id';
DELETE FROM app.ai_message WHERE tenant_id = :'tenant_id';
DELETE FROM app.ai_conversation WHERE tenant_id = :'tenant_id';

\if :clear_audit
ALTER TABLE app.audit_log DISABLE TRIGGER trg_append_only;
DELETE FROM app.audit_log WHERE tenant_id = :'tenant_id' AND action = 'auth.demo_session';
ALTER TABLE app.audit_log ENABLE TRIGGER trg_append_only;
\endif

ALTER TABLE app.case_action ENABLE TRIGGER trg_append_only;
ALTER TABLE app.alert_event ENABLE TRIGGER trg_append_only;
ALTER TABLE app.session_note ENABLE TRIGGER trg_append_only;
ALTER TABLE app.ai_message ENABLE TRIGGER trg_append_only;

COMMIT;
