CREATE TABLE inbox (
    order_id UUID PRIMARY KEY,
    user_id TEXT NOT NULL,
    amount BIGINT NOT NULL CHECK (amount > 0),
    received_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    processed_at TIMESTAMPTZ
);

CREATE INDEX inbox_pending_idx ON inbox (received_at, order_id)
    WHERE processed_at IS NULL;

CREATE TABLE outbox (
    order_id UUID PRIMARY KEY REFERENCES inbox (order_id),
    outcome TEXT NOT NULL CHECK (outcome IN ('success', 'fail')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    published_at TIMESTAMPTZ
);

CREATE INDEX outbox_unpublished_idx ON outbox (created_at, order_id)
    WHERE published_at IS NULL;
