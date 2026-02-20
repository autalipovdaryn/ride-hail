package rideevent

import "database/sql"

type rideEvent struct {
	DB *sql.DB
}

func NewRideEventRepository(db *sql.DB) *rideEvent {
	return &rideEvent{DB: db}
}
