package locationfanout

import (
	"context"
	"database/sql"
	"log/slog"
	"time"

	"driver-service/internal/models"
)

type outboxRepository interface {
	GetAllPendingEvents(ctx context.Context, tx *sql.Tx) ([]models.OutboxEvent, error)
	UpdateToRetry(ctx context.Context, tx *sql.Tx, id int64, backoff time.Duration) error
	UpdateEventSent(ctx context.Context, tx *sql.Tx, id int64) error
}

type publisher interface {
	PublishLocationFanout(body []byte) error
}

type service struct {
	db *sql.DB

	repository outboxRepository
	p          publisher

	log *slog.Logger
}

func NewService(db *sql.DB, p publisher, repository outboxRepository, log *slog.Logger) *service {
	return &service{
		db:         db,
		p:          p,
		repository: repository,
		log:        log,
	}
}

func (s *service) OutboxWorker(ctx context.Context) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.processBatch(ctx)
		}
	}
}

func (s *service) processBatch(ctx context.Context) {
	const op = "locationOutbox.processBatch"
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		s.log.Error("failed to start transaction", slog.Any("error", err), slog.String("op", op))
		return
	}
	defer tx.Rollback()

	events, err := s.repository.GetAllPendingEvents(ctx, tx)
	if err != nil {
		s.log.Error("Get events error", slog.Any("error", err), slog.String("op", op))
		return
	}

	if len(events) == 0 {
		return
	}

	for _, evt := range events {
		err = s.p.PublishLocationFanout(evt.Payload)

		if err == nil {
			if err = s.repository.UpdateEventSent(ctx, tx, evt.ID); err != nil {
				s.log.Error("Update event status error", slog.Any("error", err), slog.Any("eventID", evt.ID), slog.String("op", op))
			}
			continue
		}

		backoff := time.Duration(1<<evt.Attempts) * time.Second
		if backoff > time.Minute {
			backoff = time.Minute
		}

		if err = s.repository.UpdateToRetry(ctx, tx, evt.ID, backoff); err != nil {
			s.log.Error("Update event to retry error", slog.Any("error", err), slog.Any("eventID", evt.ID), slog.String("op", op))
		}
		s.log.Error("outbox publish failed",
			slog.Int64("event_id", evt.ID),
			slog.Any("error", err),
			slog.String("op", op),
		)
	}
	if err := tx.Commit(); err != nil {
		s.log.Error("commit failed", slog.Any("error", err), slog.String("op", op))
	}
}
