-- name: InsertAuditEvent :exec
INSERT INTO audit_events (occurred_at, actor_account_uuid, actor_role, action, entity_type, entity_uuid, outcome, metadata)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: ListAuditEventsByEntity :many
SELECT * FROM audit_events
WHERE entity_type = $1 AND entity_uuid = $2
ORDER BY occurred_at ASC, id ASC;
