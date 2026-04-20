-- +goose Up
CREATE TABLE IF NOT EXISTS orders (
    id BIGSERIAL PRIMARY KEY,
    status      VARCHAR(50) NOT NULL DEFAULT 'created',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    payload     JSONB
);

CREATE INDEX IF NOT EXISTS idx_orders_status ON orders (status);

-- +goose Down
DROP TABLE IF EXISTS orders;
