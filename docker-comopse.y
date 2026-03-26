version: "3.9"

services:
  rabbitmq:
    image: rabbitmq:3.13-management
    container_name: rabbitmq
    ports:
      - "5672:5672"
      - "15672:15672"
    environment:
      - RABBITMQ_DEFAULT_USER=guest
      - RABBITMQ_DEFAULT_PASSWORD=guest
    healthcheck:
      test: ["CMD", "rabbitmq-diagnostics", "check_port_connectivity"]
      interval: 5s
      timeout: 5s
      retries: 5
  db:
    image: postgres:16
    environment:
      POSTGRES_USER: ridehail_user
      POSTGRES_PASSWORD: ridehail_pass
      POSTGRES_DB: ridehail_db
    ports:
      - "5432:5432"
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U ridehail_user -d ridehail_db"]
      interval: 5s
      timeout: 5s
      retries: 5
    volumes:
      - pgdata:/var/lib/postgresql/data

  ride-migrate:
    image: migrate/migrate
    depends_on:
      db:
        condition: service_healthy
    volumes:
      - ./services/ride-service/migrations:/migrations
    command:
      [
        "-path", "/migrations",
        "-database", "postgres://ridehail_user:ridehail_pass@db:5432/ridehail_db?sslmode=disable&x-migrations-table=ride_schema_migrations",
        "up"
      ]
    restart: on-failure
  
  driver-migrate:
    image: migrate/migrate
    depends_on:
      ride-migrate:
        condition: service_completed_successfully
      db:
        condition: service_healthy
    volumes:
      - ./services/driver-service/migrations:/migrations
    command:
      [
        "-path", "/migrations",
        "-database", "postgres://ridehail_user:ridehail_pass@db:5432/ridehail_db?sslmode=disable&x-migrations-table=driver_schema_migrations",
        "up"
      ]
    restart: on-failure

volumes:
  pgdata: