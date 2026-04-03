package locationoutbox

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
	const op = "repository.locationOutbox.InsertOutboxEvent"

	stmt := `
	INSERT INTO location_outbox_events (event_type, payload)
	VALUES ($1, $2);
	`

	_, err := tx.ExecContext(ctx, stmt, event.EventType, event.Payload)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *outboxRepository) GetAllPendingEvents(ctx context.Context, tx *sql.Tx) ([]models.OutboxEvent, error) {
	const op = "repository.locationOutbox.GetAllPendingEvents"
	stmt := `
	SELECT id, payload, attempts FROM location_outbox_events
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
	const op = "repository.locationOutbox.UpdateToRetry"

	stmt := `
	UPDATE location_outbox_events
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
	const op = "repository.locationOutbox.UpdateEventSent"

	stmt := `
	UPDATE location_outbox_events
	SET status = 'SENT'
	WHERE id = $1
	`

	_, err := tx.ExecContext(ctx, stmt, id)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
