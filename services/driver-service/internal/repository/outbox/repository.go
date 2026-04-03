package outbox

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"driver-service/internal/models"
)

type outboxRepository struct {
	db *sql.DB
}

func NewOutboxRepository(db *sql.DB) *outboxRepository {
	return &outboxRepository{
		db: db,
	}
}

func (r *outboxRepository) InsertOutboxEvent(ctx context.Context, tx *sql.Tx, event models.OutboxEvent) error {
	const op = "repository.Outbox.InsertOutboxEvent"

	stmt := `
	INSERT INTO driver_outbox_events (event_type, routing_key, payload)
	VALUES ($1, $2, $3);
	`

	_, err := tx.ExecContext(ctx, stmt, event.EventType, event.RoutingKey, event.Payload)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *outboxRepository) GetAllPendingEvents(ctx context.Context, tx *sql.Tx) ([]models.OutboxEvent, error) {
	const op = "repository.Outbox.GetAllPendingEvents"
	stmt := `
	SELECT id, routing_key, payload, attempts FROM driver_outbox_events
	WHERE status = 'PENDING' AND next_retry_at <= now()
	ORDER BY id 
	LIMIT 50
	FOR UPDATE SKIP LOCKED
	`

	rows, err := tx.QueryContext(ctx, stmt)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	events := make([]models.OutboxEvent, 0, 50)

	for rows.Next() {
		var evt models.OutboxEvent
		if err = rows.Scan(
			&evt.ID,
			&evt.RoutingKey,
			&evt.Payload,
			&evt.Attempts,
		); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		events = append(events, evt)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return events, nil
}

func (r *outboxRepository) UpdateToRetry(ctx context.Context, tx *sql.Tx, id int64, backoff time.Duration) error {
	const op = "infrastructure.postgres.UpdateToRetry"

	stmt := `
	UPDATE driver_outbox_events
			SET attempts = attempts + 1,
			    next_retry_at = now() + $2::interval
			WHERE id = $1
	`

	_, err := tx.ExecContext(ctx, stmt, id, fmt.Sprintf("%f seconds", backoff.Seconds()))
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *outboxRepository) UpdateEventSent(ctx context.Context, tx *sql.Tx, id int64) error {
	const op = "infrastructure.postgres.UpdateEventSent"

	stmt := `
	UPDATE driver_outbox_events
	SET status = 'SENT'
	WHERE id = $1
	`

	_, err := tx.ExecContext(ctx, stmt, id)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
