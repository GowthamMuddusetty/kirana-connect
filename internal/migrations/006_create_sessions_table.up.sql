CREATE TABLE IF NOT EXISTS sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    revocation_reason VARCHAR(20) DEFAULT NULL
        CHECK (revocation_reason IN ('logout', 'compromised', 'admin')),
    revoked_at TIMESTAMPTZ DEFAULT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMPTZ NOT NULL
        CONSTRAINT sessions_expiry_check
        CHECK (expires_at > created_at),

    CONSTRAINT sessions_id_user_id_key UNIQUE (id, user_id),

    FOREIGN KEY (user_id) REFERENCES users(id)
        ON DELETE RESTRICT
);

CREATE INDEX IF NOT EXISTS idx_sessions_user_id
    ON sessions(user_id);