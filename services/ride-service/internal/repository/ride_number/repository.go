package ridenumber

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type rideCounterRepository struct {
	DB *sql.DB
}

func NewRideNumberRepository(db *sql.DB) *rideCounterRepository {
	return &rideCounterRepository{DB: db}
}

func (r *rideCounterRepository) GetRideNumber(ctx context.Context, tx *sql.Tx) (string, error) {
	const op = "repository.RideCounter.GetRideCounter"
	stmt := `
	SELECT last_number FROM ride_counters
	WHERE ride_date = $1
	FOR UPDATE;
	`

	var last int
	today := time.Now().UTC().Truncate(24 * time.Hour)
	err := tx.QueryRowContext(ctx, stmt, today).Scan(&last)

	switch {
	case err == sql.ErrNoRows:
		last = 1
		_, err := tx.ExecContext(ctx, `
		INSERT INTO ride_counters (ride_date, last_number)
		VALUES ($1, $2);
		`,
			today, last,
		)
		if err != nil {
			return "", fmt.Errorf("%s: %w", op, err)
		}

	case err != nil:
		return "", fmt.Errorf("%s: %w", op, err)
	default:
		last++
		_, err := tx.ExecContext(
			ctx,
			`UPDATE ride_counters
			SET last_number = $2
			WHERE ride_date = $1;`,
			today,
			last,
		)
		if err != nil {
			return "", fmt.Errorf("%s: %w", op, err)
		}
	}

	rideNumber := fmt.Sprintf(
		"RIDE_%s_%03d",
		today.Format("20060102"),
		last,
	)
	return rideNumber, nil
}
