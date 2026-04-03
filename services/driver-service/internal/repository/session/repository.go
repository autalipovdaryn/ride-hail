package session

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	errs "driver-service/internal/errors"
	"driver-service/internal/models"
)

type repository struct {
	DB *sql.DB
}

func NewRepository(db *sql.DB) *repository {
	return &repository{
		DB: db,
	}
}

func (r *repository) UpdateSessionStats(
	ctx context.Context,
	tx *sql.Tx,
	driverID string,
	earnings int64,
) error {
	const op = "repository.session.UpdateSessionStats"

	stmt := `
	UPDATE driver_sessions
	SET 
		total_rides = total_rides + 1,
		total_earnings = total_earnings + $2
	WHERE driver_id = $1
	AND ended_at IS NULL;
	`

	res, err := tx.ExecContext(ctx, stmt, driverID, earnings)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if rows == 0 {
		return fmt.Errorf("%s: no active session", op)
	}

	return nil
}

func (r *repository) StopSession(ctx context.Context, tx *sql.Tx, driverId string) (models.Session, error) {
	const op = "repository.session.StopSession"

	stmt := `
	SELECT id, started_at, total_rides, total_earnings
	FROM driver_sessions
	WHERE driver_id = $1
  AND ended_at IS NULL
	LIMIT 1;
	`

	var session models.Session

	if err := tx.QueryRowContext(ctx, stmt, driverId).Scan(
		&session.ID,
		&session.StartedAt,
		&session.TotalRides,
		&session.TotalEarnings,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.Session{}, fmt.Errorf("%s: %w", op, errs.ErrNotFound)
		}
		return models.Session{}, fmt.Errorf("%s: %w", op, err)
	}

	session.EndedAt = time.Now()

	stmt = `
	UPDATE driver_sessions
	SET ended_at = $2
	WHERE id = $1 AND ended_at IS NULL
	`

	_, err := tx.ExecContext(ctx, stmt, session.ID, session.EndedAt)
	if err != nil {
		return models.Session{}, fmt.Errorf("%s: %w", op, err)
	}

	return session, nil
}

func (r *repository) StartSession(ctx context.Context, tx *sql.Tx, driverId string) (string, error) {
	const op = "repository.session.StartSession"

	stmt := `
	INSERT INTO driver_sessions (driver_id)
	VALUES ($1)
	RETURNING id;
	`

	var id string
	if err := tx.QueryRowContext(ctx, stmt, driverId).Scan(&id); err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	return id, nil
}
