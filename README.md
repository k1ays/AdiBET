# AdiBET

Полноценная платформа онлайн-ставок с микросервисной архитектурой,
gRPC между сервисами, NATS для событий, наблюдаемостью (Prometheus,
Grafana, Loki, Jaeger) и React-фронтендом.

## Архитектура

```
                      ┌────────────────────────────┐
                      │       React Frontend       │
                      │     Vite + TS + Tailwind   │
                      └─────────────┬──────────────┘
                                    │  HTTP /api
                      ┌─────────────▼──────────────┐
                      │        API Gateway         │
                      │   (chi router, JWT,        │
                      │   rate-limit, metrics)     │
                      └─┬──────┬──────┬──────┬─────┘
                gRPC    │      │      │      │   gRPC
            ┌───────────▼┐ ┌───▼─┐ ┌──▼──┐ ┌─▼─────────┐
            │ user-svc   │ │match│ │ bet │ │notify-svc │
            │ auth/wallet│ │svc  │ │ svc │ │  email    │
            └─────┬──────┘ └──┬──┘ └──┬──┘ └────┬──────┘
                  │           │       │         │
                  │           │       │         │
       ┌──────────┴────┐ ┌────┴───┐ ┌─┴──┐ ┌────┴────────┐
       │ postgres-user │ │postgres│ │... │ │ postgres-not│
       └───────────────┘ └────────┘ └────┘ └─────────────┘
                  │           │       │         │
                  └─────┬─────┴───┬───┴─────────┘
                        │         │
                     Redis      NATS
                        │         │
                        └────┬────┘
                             │
                  ┌──────────▼──────────┐
                  │ Prometheus / Grafana│
                  │ Loki  Jaeger        │
                  └─────────────────────┘
```

## Сервисы

| Сервис | Описание |
| --- | --- |
| `user-service` | регистрация, логин, JWT, кошельки, транзакции, ивент `user.registered` |
| `match-service` | спорт, команды, матчи, коэффициенты, симулятор результатов (event `match.started`, `match.finished`, `odds.updated`) |
| `bet-service` | размещение ставок, расчёт по матчу из `match.finished`, выплаты, лидерборд |
| `notification-service` | подписан на NATS, рассылает email через SMTP (MailHog в dev) |
| `api-gateway` | HTTP REST, JWT-middleware, прокси к gRPC, rate-limit, метрики |
| `frontend` | React SPA с авторизацией, матчами, бет-слипом, кошельком, лидербордом, админкой |

## Запуск

```bash
docker compose up --build
```

Сервисы и UI:

- Frontend: http://localhost:5173
- API Gateway: http://localhost:8080/api
- Grafana: http://localhost:3000 (admin / admin)
- Prometheus: http://localhost:9090
- Jaeger: http://localhost:16686
- MailHog UI: http://localhost:8025
- NATS monitor: http://localhost:8222

Стартовая учётная запись администратора:

- email: `admin@adibet.local`
- password: `password`
- баланс 10000.00 USD

## Локальная разработка

Go-сервисы собираются как монорепа:

```bash
go build ./...
go test ./...
```

Фронтенд:

```bash
cd frontend
npm install
npm run dev
```

## Структура

```
cmd/                 # main.go каждого сервиса
proto/               # gRPC контракты
gen/                 # сгенерированные proto-биндинги
internal/
  shared/            # общая инфраструктура (config, logger, metrics, postgres, redis, nats, jwt, grpc, http)
  usersvc/           # доменный код user-service (domain / repository / usecase / delivery)
  matchsvc/          # match-service (с симулятором)
  betsvc/            # bet-service (gRPC + NATS consumer)
  notificationsvc/   # notification-service (NATS consumer + SMTP)
  gateway/           # API Gateway (chi router, middleware, handlers)
infra/
  postgres/<svc>/    # init.sql каждой БД
  prometheus/        # prometheus.yml
  grafana/           # provisioning + дашборды
  loki/              # loki-config.yaml
  promtail/          # promtail.yaml
docker/              # Dockerfile.service, Dockerfile.frontend, nginx.conf
docker-compose.yml
frontend/            # Vite + React + Tailwind SPA
```

## Основные API

| Метод | Путь | Описание |
| --- | --- | --- |
| POST | `/api/auth/register` | регистрация |
| POST | `/api/auth/login` | логин |
| POST | `/api/auth/refresh` | обновление токена |
| GET | `/api/matches` | список матчей |
| GET | `/api/matches/sports` | список видов спорта |
| GET | `/api/matches/{id}` | детали матча + odds + result |
| GET | `/api/profile` | профиль (auth) |
| GET | `/api/wallet` | баланс (auth) |
| POST | `/api/wallet/deposit` | пополнение |
| POST | `/api/wallet/withdraw` | вывод |
| GET | `/api/transactions` | история транзакций |
| POST | `/api/bets` | сделать ставку (auth) |
| GET | `/api/bets` | мои ставки |
| GET | `/api/bets/leaderboard` | лидерборд |
| POST | `/api/bets/{id}/cancel` | отмена pending-ставки |
| GET | `/api/notifications` | мои уведомления |
| POST | `/api/admin/matches` | создать матч (admin) |
| POST | `/api/admin/matches/{id}/close` | завершить матч (admin) |
| POST | `/api/admin/odds` | обновить odds (admin) |

## События NATS

| Subject | Producer | Consumer |
| --- | --- | --- |
| `user.registered` | user-service | notification-service |
| `match.started` | match-service | — |
| `match.finished` | match-service | bet-service |
| `odds.updated` | match-service | — |
| `bet.created` | bet-service | notification-service |
| `bet.won` | bet-service | notification-service |
| `bet.lost` | bet-service | notification-service |
| `bet.cancelled` | bet-service | — |
