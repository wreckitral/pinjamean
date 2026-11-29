-- name: GetLoanByID :one
SELECT * FROM loans WHERE uuid = $1;

-- name: SaveLoan :exec
INSERT INTO loans (uuid, borrower_uuid, officer_uuid, amount_idr, term_months, loan_type, interest_rate_apr, status, created_at, updated_at, assigned_to_uuid, analyst_uuid, rejection_reason)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
ON CONFLICT (uuid) DO UPDATE
SET assigned_to_uuid = EXCLUDED.assigned_to_uuid,
    analyst_uuid = EXCLUDED.analyst_uuid,
    rejection_reason = EXCLUDED.rejection_reason,
    status = EXCLUDED.status,
    updated_at = EXCLUDED.updated_at;

-- name: ListPendingLoans :many
SELECT * FROM loans
WHERE status = 'PENDING'
ORDER BY created_at ASC, uuid ASC
LIMIT $1 OFFSET $2;

-- name: CountPendingLoans :one
SELECT COUNT(*) FROM loans
WHERE status = 'PENDING';

-- name: ListLoansByOfficer :many
SELECT * FROM loans
WHERE officer_uuid = $1
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
ORDER BY created_at DESC, uuid ASC
LIMIT $2 OFFSET $3;

-- name: CountLoansByOfficer :one
SELECT COUNT(*) FROM loans
WHERE officer_uuid = $1
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'));

