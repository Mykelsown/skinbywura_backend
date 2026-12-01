DROP TABLE IF EXISTS payment_attempts;
ALTER TABLE orders DROP CONSTRAINT IF EXISTS orders_payment_status_check;
ALTER TABLE orders
    DROP COLUMN IF EXISTS payment_reference,
    DROP COLUMN IF EXISTS paid_at,
    DROP COLUMN IF EXISTS payment_status;
