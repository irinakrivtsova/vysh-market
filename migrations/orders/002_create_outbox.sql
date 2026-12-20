CREATE TABLE outbox (
    order_id UUID PRIMARY KEY REFERENCES orders (id),
    user_id TEXT NOT NULL,
    amount BIGINT NOT NULL CHECK (amount > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    published_at TIMESTAMPTZ
);

CREATE INDEX outbox_unpublished_idx ON outbox (created_at, order_id)
    WHERE published_at IS NULL;
