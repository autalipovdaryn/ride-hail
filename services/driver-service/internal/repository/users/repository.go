package users

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	errs "driver-service/internal/errors"
	"driver-service/internal/models"
)

type repository struct {
	DB *sql.DB
}

func NewUserRepository(db *sql.DB) *repository {
	return &repository{DB: db}
}

func (r *repository) GetUserByID(ctx context.Context, tx *sql.Tx, id string) (models.User, error) {
	const op = "repository.users.GetUserByID"

	stmt := `
	SELECT id, email, role, status FROM users
	WHERE id = $1;
	`

	user := models.User{}
	if err := tx.QueryRowContext(ctx, stmt, id).Scan(
		&user.ID,
		&user.Email,
		&user.Role,
		&user.Status,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.User{}, errs.ErrNotFound
		}
		return models.User{}, fmt.Errorf("%s: %w", op, err)
	}

	return user, nil
}

func (r *repository) CreateUser(ctx context.Context, tx *sql.Tx, user models.User) (string, error) {
	const op = "repository.users.CreateUser"

	stmt := `
	INSERT INTO users (email, role, status, password_hash)
	VALUES ($1, $2, $3, $4) RETURNING id
	`
	var id string
	if err := tx.QueryRowContext(ctx, stmt, user.Email, user.Role, user.Status, user.PasswordHash).Scan(&id); err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}
	return id, nil
}

func (r *repository) GetUserByEmail(ctx context.Context, email string) (models.User, error) {
	const op = "repository.users.CheckUser"

	stmt := `
	SELECT id, role, password_hash from users
	WHERE email = $1;
	`
	var user models.User
	if err := r.DB.QueryRowContext(ctx, stmt, email).Scan(
		&user.ID,
		&user.Role,
		&user.PasswordHash,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.User{}, fmt.Errorf("%s: %w", op, errs.ErrNotFound)
		}
		return models.User{}, fmt.Errorf("%s: %w", op, err)
	}

	return user, nil
}
