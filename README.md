# Bet Company — Microservices Betting Platform

## Architecture

```
Frontend (React)
      |
  API Gateway
      |
-------------------------------
|        |        |           |
User  Match    Bet      Notification
Service Service Service  Service
|        |        |           |
PG      PG       PG          PG
        Redis   Redis
              NATS
```

## Services

| Service              | Port  | Description                          |
|----------------------|-------|--------------------------------------|
| API Gateway          | 8080  | HTTP entrypoint, JWT, routing        |
| User Service         | 50051 | Auth, wallet, transactions           |
| Match Service        | 50052 | Matches, odds, simulation            |
| Bet Service          | 50053 | Placing bets, settlement, payouts    |
| Notification Service | —     | Email notifications via SMTP         |

## Tech Stack

- **Go** — all backend services
- **gRPC** — inter-service communication
- **PostgreSQL** — persistent storage per service
- **Redis** — caching
- **NATS** — async event bus
- **JWT** — authentication
- **Docker Compose** — local orchestration
- **Prometheus + Grafana + Loki + Jaeger** — observability

## Run

```bash
docker-compose up --build
```

## Project Structure

```
bet-company/
├── api-gateway/
├── user-service/
├── match-service/
├── bet-service/
├── notification-service/
├── frontend/
├── monitoring/
└── docker-compose.yml
```
