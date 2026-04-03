CREATE TABLE location_outbox_events (
    id            BIGSERIAL PRIMARY KEY,
    event_type    TEXT        NOT NULL,
    payload       JSONB       NOT NULL,
    status        TEXT        NOT NULL DEFAULT 'PENDING',
    attempts      INT         NOT NULL DEFAULT 0,
    next_retry_at TIMESTAMP   NOT NULL DEFAULT now(),
    created_at    TIMESTAMP   NOT NULL DEFAULT now()
);

CREATE INDEX idx_location_outbox_pending
ON location_outbox_events (status, next_retry_at);