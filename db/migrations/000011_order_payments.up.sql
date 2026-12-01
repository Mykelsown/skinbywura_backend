-- Online card payments (Paystack). Manual payments keep working: the owner confirms them as before.
ALTER TABLE orders
    ADD COLUMN IF NOT EXISTS payment_status TEXT NOT NULL DEFAULT 'unpaid',
    ADD COLUMN IF NOT EXISTS paid_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS payment_reference TEXT;

ALTER TABLE orders
    ADD CONSTRAINT orders_payment_status_check CHECK (payment_status IN ('unpaid', 'paid'));

-- One row per "Pay now" click. Paystack references cannot be reused, so each attempt gets its own,
-- and a webhook for any attempt can be traced back to its order and expected amount.
CREATE TABLE IF NOT EXISTS payment_attempts (
    reference TEXT PRIMARY KEY,
    order_id BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    amount_kobo BIGINT NOT NULL CHECK (amount_kobo > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_payment_attempts_order ON payment_attempts(order_id);
