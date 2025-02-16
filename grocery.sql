CREATE TABLE grocery_list (
    id BINARY(16) PRIMARY KEY DEFAULT (UUID_TO_BIN(UUID())), -- Store UUID in binary format
    item_name VARCHAR(255) NOT NULL,
    quantity INT NOT NULL,
    category VARCHAR(100) NOT NULL,
    added_date TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
