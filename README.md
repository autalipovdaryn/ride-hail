# Ride-Hail

A distributed, real-time ride-hailing backend built with Go. The project explores service-oriented architecture (SOA), asynchronous messaging, geospatial queries, and real-time communication between passengers and drivers.

## Overview

Ride-Hail models the backend of a ride-booking platform, from requesting a ride and matching a nearby driver to tracking location and managing the ride lifecycle.

Developed as a portfolio and educational project during the Alem programming course, with an emphasis on production-oriented backend engineering.

## Core capabilities

- Ride requests and lifecycle management.
- Driver availability, location tracking, and proximity-based matching.
- Asynchronous inter-service communication using RabbitMQ.
- Real-time passenger and driver communication using WebSocket.
- JWT-based authentication and role-aware access.
- PostgreSQL persistence and PostGIS geospatial operations.
- Transactional outbox pattern for reliable event publication.

## Architecture

The system is organized into three services with distinct responsibilities.

| Service | Responsibility |
| --- | --- |
| Ride Service | Ride requests, ride state management, and passenger-side coordination |
| Driver & Location Service | Driver availability, location updates, and driver matching |
| Admin Service | Administrative operations |

```mermaid
flowchart TD
    P[Passenger] -->|HTTP / WebSocket| R[Ride Service]
    D[Driver] -->|HTTP / WebSocket| L[Driver & Location Service]
    A[Administrator] -->|HTTP| S[Admin Service]
    R <-->|Events| Q[RabbitMQ]
    L <-->|Events| Q
    R --> DB[(PostgreSQL / PostGIS)]
    L --> DB
```

The diagram represents the high-level architecture rather than an exhaustive deployment topology. The project uses a shared PostgreSQL database with service-specific migrations instead of a separate database instance per service.

## Technology stack

| Technology | Purpose |
| --- | --- |
| Go | Backend services and concurrent processing |
| PostgreSQL 16 | Persistent relational storage |
| PostGIS | Geospatial data and proximity queries |
| RabbitMQ | Asynchronous messaging and service coordination |
| Gorilla WebSocket | Bidirectional real-time communication |
| JWT | Authentication |
| Docker / Docker Compose | Local infrastructure and container orchestration |
| golang-migrate | Database schema migrations |

## Ride lifecycle

A typical workflow is:

1. A passenger submits a ride request.
2. The system searches for available nearby drivers.
3. A driver receives a ride offer and responds.
4. The assigned driver and passenger receive ride updates.
5. The ride progresses through its lifecycle until completion or cancellation.

HTTP is used for request-response operations, RabbitMQ for asynchronous coordination, and WebSocket for live client updates.

## Reliability and engineering practices

The project explores the following backend engineering patterns:

- Transactional outbox: persist business changes and outgoing events within a database transaction, then publish pending events through a background worker.
- Explicit ride state transitions to protect business invariants.
- Concurrent processing using Go goroutines and channels.
- Context-based cancellation and graceful shutdown.
- RabbitMQ connection recovery and structured logging.
- Separation of transport, business logic, and persistence responsibilities.

## Getting started

### Prerequisites

- Go (use the version specified in the relevant `go.mod` file)
- Docker with Docker Compose
- Git

### Local development

From the repository root, start the configured containers:

```bash
docker compose up --build
```

Inspect container status and logs:

```bash
docker compose ps
docker compose logs -f
```

Stop the environment:

```bash
docker compose down
```

Database migrations are organized by service. Consult the repository's Compose configuration and migration directories for the exact startup order, environment variables, exposed ports, and migration commands.

## API and real-time communication

The application interface is organized around the following operations:

| Transport | Operations |
| --- | --- |
| HTTP | Registration, authentication, ride requests, cancellation, driver availability and location |
| WebSocket | Passenger notifications, driver offers, ride status and location updates |
| RabbitMQ | Internal ride and driver coordination events |

The exact routes, event names, payload schemas, and authentication handshake should be taken from the service router and handler implementations.

## Testing

Run Go tests from each service's Go module directory:

```bash
go test ./...
go test -race ./...
```

Integration tests may require running PostgreSQL, PostGIS, and RabbitMQ. No test coverage or performance figures are claimed here.

## Project goals

- Design a distributed backend around a realistic ride-hailing domain.
- Practice event-driven communication and distributed state coordination.
- Work with geospatial data and real-time client connections.
- Explore reliability, concurrency, and service boundaries in Go.

## Author

**Daryn Autalipov** — Go Backend Developer

[GitHub](https://github.com/autalipovdaryn)
