-- Purpose:
-- Automatically update the updated_at column whenever
-- an existing record is updated.
--
-- MySQL supports ON UPDATE CURRENT_TIMESTAMP,
-- but PostgreSQL does not support this syntax.
-- Therefore, we use a trigger function.
--
-- How it works:
-- 1. An UPDATE query is executed on a table.
-- 2. The trigger runs before the record is updated.
-- 3. The function sets updated_at to CURRENT_TIMESTAMP.
-- 4. The modified record is saved in the database.
--
-- NEW represents the record containing the updated values.
-- RETURN NEW allows PostgreSQL to save the modified record.
--
-- We reuse the same function for users, customers,
-- vendors, and shops to avoid duplicate logic.
--
-- Benefit:
-- The application does not need to manually update
-- the updated_at column in every UPDATE query.
CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_users_updated_at
BEFORE UPDATE ON users
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TRIGGER trg_customers_updated_at
BEFORE UPDATE ON customers
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TRIGGER trg_vendors_updated_at
BEFORE UPDATE ON vendors
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TRIGGER trg_shops_updated_at
BEFORE UPDATE ON shops
FOR EACH ROW EXECUTE FUNCTION set_updated_at();