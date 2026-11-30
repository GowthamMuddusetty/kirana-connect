CREATE TABLE IF NOT EXISTS vendors (
    id BINARY(16) PRIMARY KEY DEFAULT (UUID_TO_BIN(UUID())),
    user_id BINARY(16) NOT NULL UNIQUE,
    business_name VARCHAR(150) NOT NULL,
    gst_number VARCHAR(15) UNIQUE DEFAULT NULL,
    verification_status ENUM('pending', 'approved', 'rejected')
        NOT NULL DEFAULT 'pending',
    status ENUM('active', 'inactive') NOT NULL DEFAULT 'inactive',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
        ON UPDATE CURRENT_TIMESTAMP,

    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE RESTRICT
);