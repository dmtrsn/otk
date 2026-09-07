-- The composite order supports both newest-first and reverse scans with a
-- deterministic ID tie-breaker. It supersedes the timestamp-only index.
DROP INDEX IF EXISTS audit_created_idx;
CREATE INDEX IF NOT EXISTS audit_created_id_idx ON audit_log (created_at DESC, id DESC);
