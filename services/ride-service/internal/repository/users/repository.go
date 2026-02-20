package users

import "database/sql"

type user struct {
	DB *sql.DB
}

func NewUserRepository(db *sql.DB) *user {
	return &user{DB: db}
}
