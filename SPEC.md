# Pinjaman: hardening spec (ERP rules)

## Items (ONE per run, top to bottom; each needs tests)
- [x] 1. Authorize GetLoanByUuid: officers fetch only loans they submitted; credit analysts and supervisors fetch any. Disallowed fetch returns 404. Cover every role, an officer requesting another officer's loan, and unauthenticated.
- [ ] 2. Maker-checker in the domain: approving or rejecting a loan you submitted returns a domain error, surfaced as 403 at HTTP. Unit tests at domain, app and ports.
- [ ] 3. Audit port + in-memory implementation: append-only AuditRecorder interface (no update/delete) with event fields: occurred_at (UTC), actor_account_uuid, actor_role, action, entity_type, entity_uuid, outcome (success|denied), metadata. Unit tests.
- [ ] 4. Record audit events in the app layer for submit, approve, reject, reassign and view, including DENIED attempts.
- [ ] 5. Postgres audit adapter + migration 000008 (append-only audit_events). Human runs make test-integration before merge.
- [ ] 6. Document auth in api/openapi/loans.yml: bearerAuth on all routes, plus 401/403/404 responses.
- [ ] 7. Identity module tests: app (command/query) and ports layers.
- [ ] 8. Keep a single logging library in common/logs (the one the app layer uses).

## Done means
All boxes ticked and ./check.sh exits 0. DB-touching items also need a human-run make test-integration.
