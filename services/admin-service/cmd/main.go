package main

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"admin-service/internal/config"
	"admin-service/internal/handler"
	"admin-service/internal/logger"
	"admin-service/internal/provider"
	overviewRepo "admin-service/internal/repository/overview"
	ridesRepo "admin-service/internal/repository/rides"
	"admin-service/internal/repository/users"
	"admin-service/internal/service/auth"
	overviewSrv "admin-service/internal/service/overview"
	ridesSrv "admin-service/internal/service/rides"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	config_path := os.Getenv("CONFIG_PATH")
	_ = config_path
	secret := os.Getenv("Secret_JWT")

	cfg := config.MustLoad("./config/config.yaml")

	log := logger.SetupLogger("dev")

	if secret == "" {
		log.Error("secret key is empty")
		os.Exit(1)
	}

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable", cfg.Database.User, cfg.Database.Password, cfg.Database.Host, cfg.Database.Port, cfg.Database.Database)

	db, err := openDB(dsn)
	if err != nil {
		log.Error("DB connection faield", slog.Any("action", "db_connection_failed"), slog.Any("error", err))
		os.Exit(1)
	}
	defer db.Close()
	log.Info("DB connection", slog.Any("action", "db_connected"))

	userRepository := users.NewUserRepository(db)
	jwt := provider.NewJwtProvider(secret, 15*time.Minute)
	userService := auth.NewService(userRepository, jwt)

	overviewRepository := overviewRepo.NewRepository(db)
	ridesRepository := ridesRepo.NewRepository(db)

	overviewService := overviewSrv.NewService(overviewRepository)
	ridesService := ridesSrv.NewService(ridesRepository)

	adminServiceAddr := fmt.Sprintf("localhost:%d", cfg.Services.AdminService)
	handler := handler.New(adminServiceAddr, userService, overviewService, ridesService, log)

	server := http.Server{
		Handler: handler.Router(),

		Addr: handler.Addr,

		// TODO: in config
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 8 * time.Second,
		IdleTimeout:  10 * time.Second,
	}

	go func() {
		log.Info("Start server", slog.Any("port", handler.Addr))
		err := server.ListenAndServe()
		if err != nil && err != http.ErrServerClosed {
			log.Error("Server error", slog.Any("server", err))
		}
	}()

	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, syscall.SIGINT, syscall.SIGTERM)

	shutdownCtx, cancelShutdownCtx := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelShutdownCtx()

	sig := <-shutdown
	log.Info("signal received", slog.Any("signal", sig))

	// <-shutdown
	// log.Info("Shutting down server")

	err = server.Shutdown(shutdownCtx)
	if err != nil {
		log.Error("Shutdown error", slog.Any("error", err))
		return
	}
	log.Info("Graceful shutdown")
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
	db.SetMaxOpenConns(200)
	db.SetMaxIdleConns(100)
	db.SetConnMaxLifetime(5 * time.Minute)

	return db, nil
}
