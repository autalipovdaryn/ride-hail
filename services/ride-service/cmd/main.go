package main

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"
	"time"

	"ride-service/internal/config"
	"ride-service/internal/consumer"
	"ride-service/internal/handler"
	"ride-service/internal/logger"
	"ride-service/internal/provider"
	"ride-service/internal/publisher"
	"ride-service/internal/repository/coordinates"
	outboxRepo "ride-service/internal/repository/outbox"
	rideRepo "ride-service/internal/repository/ride"
	rideevent "ride-service/internal/repository/ride_event"
	ridenumber "ride-service/internal/repository/ride_number"
	"ride-service/internal/repository/users"
	"ride-service/internal/service/auth"
	driverresponse "ride-service/internal/service/driver_response"
	driverstatus "ride-service/internal/service/driver_status"
	"ride-service/internal/service/location"
	matchtimeout "ride-service/internal/service/match_timeout"
	outboxSrv "ride-service/internal/service/outbox"
	rideSrv "ride-service/internal/service/ride"
	"ride-service/internal/ws"

	_ "github.com/jackc/pgx/v5/stdlib"
	amqp "github.com/rabbitmq/amqp091-go"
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

	url := fmt.Sprintf(
		"amqp://%s:%s@%s:%d/",
		cfg.RabbitMQ.User, cfg.RabbitMQ.Password, cfg.RabbitMQ.Host, cfg.RabbitMQ.Port,
	)

	conn, err := amqp.DialConfig(url, amqp.Config{
		Heartbeat: 10 * time.Second,
	})
	if err != nil {
		log.Error("RabbitMQ connection faield", slog.Any("action", "rabbitmq_connection_failed"), slog.Any("error", err))
		os.Exit(1)
	}
	defer conn.Close()
	log.Info("RabbitMQ connection", slog.Any("action", "rabbit_connected"))

	// TODO: init publisher
	pub, err := publisher.New(conn)
	if err != nil {
		log.Error("Init publisher error", slog.Any("error", err), slog.String("stack", string(debug.Stack())))
		os.Exit(1)
	}

	// TODO: init consumer

	userRepository := users.NewUserRepository(db)
	jwt := provider.NewJwtProvider(secret, 15*time.Minute)
	userService := auth.NewService(userRepository, jwt)

	rideNumberRepository := ridenumber.NewRideNumberRepository(db)
	rideEventRepository := rideevent.NewRideEventRepository(db)
	coordinatesRepository := coordinates.NewCoordinatesRepository(db)
	outboxRepository := outboxRepo.NewOutboxRepository(db)
	rideRepository := rideRepo.NewRideRepository(db)

	wsHub := ws.NewWSHub()

	outboxService := outboxSrv.NewService(db, pub, outboxRepository, log)

	matchTimeoutWorker := matchtimeout.NewWorker(db, rideRepository, coordinatesRepository, rideEventRepository, 2*time.Second, log, wsHub)

	outboxCtx, outboxCtxCancel := context.WithCancel(context.Background())

	go outboxService.OutboxWorker(outboxCtx)

	go matchTimeoutWorker.Start(outboxCtx)

	driverResponseService := driverresponse.NewService(db, rideRepository, rideEventRepository, outboxRepository, wsHub, log)
	driverStatusService := driverstatus.NewService(db, rideRepository, rideEventRepository, wsHub, log)
	locationUpdateService := location.NewService(db, wsHub, coordinatesRepository, rideRepository, log)

	rideService := rideSrv.NewService(db, rideNumberRepository, rideEventRepository, userRepository, coordinatesRepository, rideRepository, outboxRepository)

	rideServiceAddr := fmt.Sprintf("localhost:%d", cfg.Services.RideService)
	handler := handler.New(rideServiceAddr, userService, rideService, log, wsHub)

	driverResponseConsumer, err := consumer.NewDriverResponse(conn, log, 5, driverResponseService)
	if err != nil {
		log.Error("create driver response consumer error", slog.Any("error", err))
		os.Exit(1)
	}
	driverStatusConsumer, err := consumer.NewDriverStatus(conn, log, 5, driverStatusService)
	if err != nil {
		log.Error("create driver status consumer error", slog.Any("error", err))
		os.Exit(1)
	}
	locationUpdateConsumer, err := consumer.NewLocationUpdate(conn, log, 5, locationUpdateService)
	if err != nil {
		log.Error("create location update consumer error", slog.Any("error", err))
		os.Exit(1)
	}

	sessionCtx, cancelSession := context.WithCancel(context.Background())

	errCh := make(chan error, 1)

	go func() {
		for {
			err := driverStatusConsumer.ListenAndServe(sessionCtx)
			if err != nil {
				log.Error("ListenDriverStatus error", slog.Any("error", err))

				time.Sleep(2 * time.Second)

				conn, err = amqp.DialConfig(url, amqp.Config{
					Heartbeat: 10 * time.Second,
				})
				if err != nil {
					log.Error("reconnect rabbitmq error", slog.Any("error", err))
					continue
				}

				driverStatusConsumer, err = consumer.NewDriverStatus(
					conn,
					log,
					5,
					driverStatusService,
				)

				if err != nil {
					log.Error("recreate consumer error", slog.Any("error", err))
					continue
				}
			}
		}
	}()

	go func() {
		for {
			err := locationUpdateConsumer.ListenAndServe(sessionCtx)
			if err != nil {
				log.Error("Listen location update error", slog.Any("error", err))

				time.Sleep(2 * time.Second)

				conn, err = amqp.DialConfig(url, amqp.Config{
					Heartbeat: 10 * time.Second,
				})
				if err != nil {
					log.Error("reconnect rabbitmq error", slog.Any("error", err))
					continue
				}

				locationUpdateConsumer, err = consumer.NewLocationUpdate(
					conn,
					log,
					5,
					locationUpdateService,
				)

				if err != nil {
					log.Error("recreate consumer error", slog.Any("error", err))
					continue
				}
			}
		}
	}()

	// go func() {
	// 	for {
	// 		if err := driverResponseConsumer.ListenAndServe(sessionCtx); err != nil {
	// 			log.Error("ListenDriverResponse error", slog.Any("error", err))
	// 			time.Sleep(2 * time.Second)

	// 			driverResponseConsumer, err = consumer.NewDriverResponse(conn, log, 5, driverResponseService)
	// 			if err != nil {
	// 				log.Error("recreate driver match consumer error", slog.Any("error", err))
	// 				continue
	// 			}

	// 		}
	// 	}
	// }()

	go func() {
		for {
			err := driverResponseConsumer.ListenAndServe(sessionCtx)
			if err != nil {
				log.Error("ListenDriverResponse error", slog.Any("error", err))

				time.Sleep(2 * time.Second)

				conn, err = amqp.DialConfig(url, amqp.Config{
					Heartbeat: 10 * time.Second,
				})
				if err != nil {
					log.Error("reconnect rabbitmq error", slog.Any("error", err))
					continue
				}

				driverResponseConsumer, err = consumer.NewDriverResponse(
					conn,
					log,
					5,
					driverResponseService,
				)

				if err != nil {
					log.Error("recreate consumer error", slog.Any("error", err))
					continue
				}
			}
		}
	}()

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

	select {
	case sig := <-shutdown:
		log.Info("signal received", slog.Any("signal", sig))
	case err := <-errCh:
		log.Error("error", slog.Any("error", err))
	}

	// <-shutdown
	// log.Info("Shutting down server")

	cancelSession()

	outboxCtxCancel()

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
