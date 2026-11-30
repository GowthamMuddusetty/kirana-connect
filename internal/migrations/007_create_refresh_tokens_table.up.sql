CREATE TABLE IF NOT EXISTS refresh_tokens (
    id BINARY(16) PRIMARY KEY DEFAULT (UUID_TO_BIN(UUID())),
    user_id BINARY(16) NOT NULL,
    session_id BINARY(16) NOT NULL,
    token_hash BINARY(32) NOT NULL UNIQUE,
    revocation_reason ENUM('logout', 'rotation', 'compromised')
        DEFAULT NULL,
    revoked_at TIMESTAMP NULL DEFAULT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMP NOT NULL,

    INDEX idx_refresh_tokens_session_id (session_id),

    FOREIGN KEY (user_id) REFERENCES users(id)
        ON DELETE RESTRICT,
    
    FOREIGN KEY (session_id) REFERENCES sessions(id)
        ON DELETE RESTRICT
);