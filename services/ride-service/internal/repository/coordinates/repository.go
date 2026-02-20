package coordinates

import "database/sql"

type coordinateRepository struct {
	DB *sql.DB
}

func NewCoordinatesRepository(db *sql.DB) *coordinateRepository {
	return &coordinateRepository{DB: db}
}
