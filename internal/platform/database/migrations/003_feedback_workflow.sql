ALTER TABLE feedback
    ADD COLUMN IF NOT EXISTS assigned_to uuid REFERENCES users(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS updated_at timestamptz NOT NULL DEFAULT now();

CREATE INDEX IF NOT EXISTS feedback_status_created_idx
    ON feedback (status, created_at DESC);
CREATE INDEX IF NOT EXISTS feedback_assigned_status_idx
    ON feedback (assigned_to, status, created_at DESC)
    WHERE assigned_to IS NOT NULL;
