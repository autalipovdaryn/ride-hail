package main

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"time"

	"ride-service/internal/config"
	"ride-service/internal/logger"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	// TODO: Load config
	cfg := config.MustLoad("./config/config.yaml")

	_ = cfg
	// TODO: setup logger: log/slog
	log := logger.SetupLogger("dev")

	// TODO: init storage: pgx/v5
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable", cfg.Database.User, cfg.Database.Password, cfg.Database.Host, cfg.Database.Port, cfg.Database.Database)
	log.Debug("data source name", slog.Any("DSN", dsn))
	db, err := openDB(dsn)
	if err != nil {
		log.Error("Db connection faield", slog.Any("action", "db_connection_failed"), slog.Any("error", err))
	}

	_ = db

	// TODO: init message queue: amqp091

	// TODO: init handler: net/http

	// TODO: init service

	// TODO: start server
}

func openDB(dsn string) (*sql.DB, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}

	pingCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err = db.PingContext(pingCtx); err != nil {
		return nil, err
	}

	return db, nil
}
