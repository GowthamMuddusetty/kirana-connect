ALTER TABLE grocery_list
ADD COLUMN user_id BINARY(16) NOT NULL,
ADD CONSTRAINT fk_grocery_user
    FOREIGN KEY (user_id) REFERENCES users(id)
    ON DELETE CASCADE;
