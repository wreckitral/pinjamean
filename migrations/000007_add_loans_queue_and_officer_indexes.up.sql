CREATE INDEX IF NOT EXISTS idx_loans_status_created_at ON loans (status, created_at ASC, uuid ASC);
CREATE INDEX IF NOT EXISTS idx_loans_officer_created_at ON loans (officer_uuid, created_at DESC, uuid ASC);
