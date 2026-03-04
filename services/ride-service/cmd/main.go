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

	"ride-service/internal/config"
	"ride-service/internal/handler"
	"ride-service/internal/logger"
	"ride-service/internal/provider"
	"ride-service/internal/repository/coordinates"
	rideRepo "ride-service/internal/repository/ride"
	ridenumber "ride-service/internal/repository/ride_number"
	"ride-service/internal/repository/users"
	"ride-service/internal/service/auth"
	rideSrv "ride-service/internal/service/ride"

	_ "github.com/jackc/pgx/v5/stdlib"
	amqp "github.com/rabbitmq/amqp091-go"
)

func main() {
	config_path := os.Getenv("CONFIG_PATH")
	_ = config_path
	secret := os.Getenv("Secret_JWT")
	cfg := config.MustLoad("./config/config.yaml")

	log := logger.SetupLogger("dev")

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable", cfg.Database.User, cfg.Database.Password, cfg.Database.Host, cfg.Database.Port, cfg.Database.Database)

	db, err := openDB(dsn)
	if err != nil {
		log.Error("DB connection faield", slog.Any("action", "db_connection_failed"), slog.Any("error", err))
		os.Exit(1)
	}
	defer db.Close()
	log.Info("DB connection", slog.Any("action", "db_connected"))

	url := fmt.Sprintf(
		"amqp://%s:%s@%s:%d/",
		cfg.RabbitMQ.User, cfg.RabbitMQ.Password, cfg.RabbitMQ.Host, cfg.RabbitMQ.Port,
	)

	conn, err := amqp.Dial(url)
	if err != nil {
		log.Error("RabbitMQ connection faield", slog.Any("action", "rabbitmq_connection_failed"), slog.Any("error", err))
		os.Exit(1)
	}
	defer conn.Close()
	log.Info("RabbitMQ connection", slog.Any("action", "rabbit_connected"))

	userRepository := users.NewUserRepository(db)
	jwt := provider.NewJwtProvider(secret, 15*time.Minute)
	userService := auth.NewService(userRepository, jwt)

	rideNumberRepository := ridenumber.NewRideNumberRepository(db)
	coordinatesRepository := coordinates.NewCoordinatesRepository(db)
	rideRepository := rideRepo.NewRideRepository(db)
	rideService := rideSrv.NewService(db, rideNumberRepository, coordinatesRepository, rideRepository)

	rideServiceAddr := fmt.Sprintf("localhost:%d", cfg.Services.RideService)
	handler := handler.New(rideServiceAddr, userService, rideService, log)

	// TODO: init service

	// TODO: init consumer

	// TODO: init publisher

	// TODO: start server
	ListenAndServeWithShutdown(log, handler)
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

func ListenAndServeWithShutdown(log *slog.Logger, handler *handler.Handler) {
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

	<-shutdown
	log.Info("Shutting down server")
	err := server.Shutdown(context.TODO())
	if err != nil {
		log.Error("Shutdown error", slog.Any("error", err))
		return
	}
	log.Info("Gracefull shutdown")
}
