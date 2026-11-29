-- 000008_create_audit_events.up.sql
CREATE TABLE audit_events (
    id                 BIGSERIAL PRIMARY KEY,
    occurred_at        TIMESTAMPTZ NOT NULL,
    actor_account_uuid UUID NOT NULL,
    actor_role         TEXT NOT NULL,
    action             TEXT NOT NULL,
    entity_type        TEXT NOT NULL,
    entity_uuid        UUID NOT NULL,
    outcome            TEXT NOT NULL,
    metadata           JSONB
);

CREATE INDEX idx_audit_events_entity ON audit_events (entity_type, entity_uuid, occurred_at ASC);

-- audit_events must be append-only: reject any UPDATE or DELETE at the
-- database level so the audit trail cannot be altered even by direct SQL
-- access or a compromised application role.
CREATE FUNCTION audit_events_reject_mutation() RETURNS TRIGGER AS $$
BEGIN
    RAISE EXCEPTION 'audit_events is append-only: % is not allowed', TG_OP;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER audit_events_no_update
    BEFORE UPDATE ON audit_events
    FOR EACH ROW
    EXECUTE FUNCTION audit_events_reject_mutation();

CREATE TRIGGER audit_events_no_delete
    BEFORE DELETE ON audit_events
    FOR EACH ROW
    EXECUTE FUNCTION audit_events_reject_mutation();
