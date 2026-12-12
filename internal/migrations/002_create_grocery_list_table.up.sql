CREATE TABLE grocery_list (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    item_name VARCHAR(255) NOT NULL,
    quantity INT NOT NULL
        CONSTRAINT grocery_quantity_check CHECK (quantity > 0),
    price INT NOT NULL DEFAULT 0
        CONSTRAINT grocery_price_check CHECK (price >= 0),
    category VARCHAR(100) NOT NULL,
    added_date TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_grocery_user
        FOREIGN KEY (user_id) REFERENCES users(id)
        ON DELETE RESTRICT
);

CREATE INDEX idx_grocery_list_user_id
    ON grocery_list(user_id);