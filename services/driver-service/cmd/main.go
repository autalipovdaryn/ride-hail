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

	"driver-service/internal/config"
	"driver-service/internal/consumer"
	"driver-service/internal/handler"
	"driver-service/internal/logger"
	"driver-service/internal/provider"
	"driver-service/internal/publisher"
	"driver-service/internal/repository/coordinates"
	"driver-service/internal/repository/drivers"
	locationhistory "driver-service/internal/repository/location_history"
	locationoutbox "driver-service/internal/repository/location_outbox"
	outboxRepo "driver-service/internal/repository/outbox"
	"driver-service/internal/repository/session"
	"driver-service/internal/repository/users"
	"driver-service/internal/service/auth"
	drivermatch "driver-service/internal/service/driver_match"
	driversession "driver-service/internal/service/driver_session"
	"driver-service/internal/service/location"
	locationfanout "driver-service/internal/service/location_fanout"
	"driver-service/internal/service/outbox"
	"driver-service/internal/service/ride"
	ridestatus "driver-service/internal/service/ride_status"
	"driver-service/internal/ws"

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
		log.Error("RabbitMQ connection failed", slog.Any("action", "rabbitmq_connection_failed"), slog.Any("error", err))
		os.Exit(1)
	}
	defer conn.Close()
	log.Info("RabbitMQ connection", slog.Any("action", "rabbit_connected"))

	driverTopicPublisher, err := publisher.New(conn)
	if err != nil {
		log.Error("Create publisher error", slog.Any("action", "rabbitmq_connection_failed"), slog.Any("error", err))
		os.Exit(1)
	}

	locationFanoutPublisher, err := publisher.NewLocationPublisher(conn)
	if err != nil {
		log.Error("Create location publisher error", slog.Any("action", "rabbitmq_connection_failed"), slog.Any("error", err))
		os.Exit(1)
	}

	jwt := provider.NewJwtProvider(secret, 15*time.Minute)
	usersRepository := users.NewUserRepository(db)
	driversRepository := drivers.NewDriversRepository(db)

	sessionRepository := session.NewRepository(db)
	coordinatesRepository := coordinates.NewCoordinatesRepository(db)

	locationHistoryRepository := locationhistory.NewRepository(db)

	outboxRepository := outboxRepo.NewOutboxRepository(db)
	locationOutboxRepository := locationoutbox.NewOutboxRepository(db)

	authService := auth.NewService(db, usersRepository, driversRepository, jwt)

	driverSessionService := driversession.NewService(db, driversRepository, sessionRepository, coordinatesRepository)

	locationHistoryService := location.NewService(db, coordinatesRepository, locationHistoryRepository, locationOutboxRepository)

	rideService := ride.NewService(db, outboxRepository, driversRepository, sessionRepository)

	wsHub := ws.NewWSHub()

	driverMatchService := drivermatch.NewService(db, driversRepository, wsHub, outboxRepository, log)
	rideStatusService := ridestatus.NewService(db, driversRepository, coordinatesRepository, outboxRepository, wsHub, log)

	outboxService := outbox.NewService(db, driverTopicPublisher, outboxRepository, log)
	locationOutboxService := locationfanout.NewService(db, locationFanoutPublisher, locationOutboxRepository, log)

	outboxCtx, outboxCtxCancel := context.WithCancel(context.Background())

	go outboxService.OutboxWorker(outboxCtx)
	go locationOutboxService.OutboxWorker(outboxCtx)

	driverServiceAddr := fmt.Sprintf("localhost:%d", cfg.Services.DriverLocationService)
	handler := handler.New(driverServiceAddr, authService, driverSessionService, locationHistoryService, wsHub, log, driverMatchService, rideService)

	driverMatchConsumer, err := consumer.NewDriverMatch(conn, log, 5, driverMatchService)
	if err != nil {
		log.Error("create driver match consumer error", slog.Any("error", err))
		os.Exit(1)
	}

	rideStatusConsumer, err := consumer.NewRideStatus(conn, log, 5, rideStatusService)
	if err != nil {
		log.Error("create ride status consumer error", slog.Any("error", err))
		os.Exit(1)
	}

	sessionCtx, cancelSession := context.WithCancel(context.Background())

	errCh := make(chan error, 1)

	// go func() {
	// 	if err := driverMatchConsumer.ListenAndServe(sessionCtx); err != nil {
	// 		log.Error("ListenDriverMatch error", slog.Any("error", err))
	// 		errCh <- err
	// 	}
	// }()

	// go func() {
	// 	for {
	// 		if err := rideStatusConsumer.ListenAndServe(sessionCtx); err != nil {
	// 			log.Error("Listen ride status error", slog.Any("error", err))
	// 			time.Sleep(2 * time.Second)
	// 			rideStatusConsumer, err = consumer.NewRideStatus(conn, log, 5, rideStatusService)
	// 			if err != nil {
	// 				log.Error("recreate ride status consumer error", slog.Any("error", err))
	// 				continue
	// 			}

	// 		}
	// 	}
	// }()

	go func() {
		for {
			err := rideStatusConsumer.ListenAndServe(sessionCtx)
			if err != nil {
				log.Error("Listen ride status error error", slog.Any("error", err))

				time.Sleep(2 * time.Second)

				conn, err = amqp.DialConfig(url, amqp.Config{
					Heartbeat: 10 * time.Second,
				})
				if err != nil {
					log.Error("reconnect rabbitmq error", slog.Any("error", err))
					continue
				}

				rideStatusConsumer, err = consumer.NewRideStatus(
					conn,
					log,
					5,
					rideStatusService,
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
	// 		if err := driverMatchConsumer.ListenAndServe(sessionCtx); err != nil {
	// 			log.Error("ListenDriverMatch error", slog.Any("error", err))
	// 			time.Sleep(2 * time.Second)
	// 			driverMatchConsumer, err = consumer.NewDriverMatch(conn, log, 5, nil)
	// 			if err != nil {
	// 				log.Error("recreate driver match consumer error", slog.Any("error", err))
	// 				continue
	// 			}

	// 		}
	// 	}
	// }()

	go func() {
		for {
			err := driverMatchConsumer.ListenAndServe(sessionCtx)
			if err != nil {
				log.Error("Listen driver match error", slog.Any("error", err))

				time.Sleep(2 * time.Second)

				conn, err = amqp.DialConfig(url, amqp.Config{
					Heartbeat: 10 * time.Second,
				})
				if err != nil {
					log.Error("reconnect rabbitmq error", slog.Any("error", err))
					continue
				}

				driverMatchConsumer, err = consumer.NewDriverMatch(
					conn,
					log,
					5,
					driverMatchService,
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
