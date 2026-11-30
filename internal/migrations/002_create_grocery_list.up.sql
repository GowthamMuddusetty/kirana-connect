CREATE TABLE grocery_list (
    id BINARY(16) PRIMARY KEY DEFAULT (UUID_TO_BIN(UUID())), -- Store UUID in binary format
    user_id BINARY(16) NOT NULL,
    item_name VARCHAR(255) NOT NULL,
    quantity INT NOT NULL,
    price INT NOT NULL DEFAULT 0,
    category VARCHAR(100) NOT NULL,
    added_date TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_grocery_user
        FOREIGN KEY (user_id) REFERENCES users(id)
        ON DELETE RESTRICT
);
