CREATE TABLE driver_outbox_events (
    id            BIGSERIAL PRIMARY KEY,
    event_type    TEXT        NOT NULL,
    routing_key   TEXT        NOT NULL,
    payload       JSONB       NOT NULL,
    status        TEXT        NOT NULL DEFAULT 'PENDING',
    attempts      INT         NOT NULL DEFAULT 0,
    next_retry_at TIMESTAMP   NOT NULL DEFAULT now(),
    created_at    TIMESTAMP   NOT NULL DEFAULT now()
);

CREATE INDEX idx_driver_outbox_pending
ON driver_outbox_events (status, next_retry_at);