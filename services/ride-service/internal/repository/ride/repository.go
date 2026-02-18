package ride

import "database/sql"

type rideRepository struct {
	DB *sql.DB
}

func NewRideRepository(db *sql.DB) *rideRepository {
	return &rideRepository{
		DB: db,
	}
}
