# transaction-aggregator

`transaction-aggregator` — backend-сервис на Go для учета и агрегации финансовых транзакций.  
Сервис хранит пользователей, счета и транзакции, а также предоставляет REST API для получения списка операций и статистики по категориям и месяцам.

## Стек

- Go
- PostgreSQL
- Docker
- Docker Compose
- `pgx` для работы с PostgreSQL
- `net/http` для REST API
- `slog` для structured logging

## Возможности

- создание транзакции
- получение транзакций пользователя
- агрегация статистики по категориям
- расчет помесячной статистики
- structured logging для HTTP-запросов, ошибок и бизнес-событий

## Запуск

Требования:

- Docker
- Docker Compose

Запуск проекта:

```bash
docker compose up --build
```

После запуска:

- API будет доступен на `http://localhost:8080`
- PostgreSQL будет доступен на `localhost:5432`

## Переменные окружения

Для сервиса `app`:

- `HTTP_ADDR=:8080`
- `POSTGRES_DSN=postgres://postgres:postgres@postgres:5432/transactions?sslmode=disable`
- `JWT_SECRET=change-me-secret`
- `JWT_TTL=24h`

Для сервиса `postgres`:

- `POSTGRES_DB=transactions`
- `POSTGRES_USER=postgres`
- `POSTGRES_PASSWORD=postgres`

## API

### `POST /auth/login`

Получить JWT токен для пользователя.

Пример запроса:

```bash
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1
  }'
```

Пример ответа:

```json
{
  "access_token": "your-jwt-token",
  "token_type": "Bearer"
}
```

### `POST /transactions`

Создать транзакцию.

Пример запроса:

```bash
curl -X POST http://localhost:8080/transactions \
  -H "Authorization: Bearer your-jwt-token" \
  -H "Content-Type: application/json" \
  -d '{
    "account_id": 1,
    "amount": 1500,
    "category": "salary",
    "type": "income",
    "date": "2026-03-01T10:00:00Z",
    "currency": "USD",
    "description": "March salary",
    "external_ref": "payroll-001"
  }'
```

Пример ответа:

```json
{
  "id": 1,
  "account_id": 1,
  "amount": 1500,
  "category": "salary",
  "type": "income",
  "date": "2026-03-01T10:00:00Z",
  "currency": "USD",
  "description": "March salary",
  "external_ref": "payroll-001",
  "created_at": "2026-03-31T12:00:00Z",
  "updated_at": "2026-03-31T12:00:00Z"
}
```

### `GET /transactions`

Получить список транзакций пользователя.

Пример запроса:

```bash
curl http://localhost:8080/transactions \
  -H "Authorization: Bearer your-jwt-token"
```

Пример ответа:

```json
{
  "transactions": [
    {
      "id": 1,
      "account_id": 1,
      "amount": 1500,
      "category": "salary",
      "type": "income",
      "date": "2026-03-01T10:00:00Z",
      "currency": "USD",
      "description": "March salary",
      "external_ref": "payroll-001",
      "created_at": "2026-03-31T12:00:00Z",
      "updated_at": "2026-03-31T12:00:00Z"
    }
  ]
}
```

### `GET /stats/categories`

Получить агрегированную статистику по категориям.

Пример запроса:

```bash
curl "http://localhost:8080/stats/categories?from=2026-03-01T00:00:00Z&to=2026-03-31T23:59:59Z" \
  -H "Authorization: Bearer your-jwt-token"
```

Пример ответа:

```json
{
  "items": [
    {
      "category": "salary",
      "transactions_count": 1,
      "total_amount": 1500,
      "currency": "USD"
    },
    {
      "category": "food",
      "transactions_count": 3,
      "total_amount": 300,
      "currency": "USD"
    }
  ]
}
```

### `GET /stats/monthly`

Получить помесячную статистику пользователя за год.

Пример запроса:

```bash
curl "http://localhost:8080/stats/monthly?year=2026" \
  -H "Authorization: Bearer your-jwt-token"
```

Пример ответа:

```json
{
  "items": [
    {
      "month": 3,
      "transactions_count": 4,
      "income_amount": 1500,
      "expense_amount": 300,
      "net_amount": 1200,
      "currency": "USD"
    }
  ]
}
```

## Архитектура

Проект построен по упрощенной clean architecture:

`HTTP handler -> service -> repository -> PostgreSQL`

Слои:

- `handler` принимает HTTP-запросы, валидирует входные данные и формирует JSON-ответы
- `service` содержит бизнес-логику, валидацию и orchestration между слоями
- `repository` инкапсулирует SQL и работу с PostgreSQL
- `domain` содержит сущности и модели статистики

## Структура проекта

```text
transaction-aggregator/
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   ├── config/
│   │   └── config.go
│   ├── domain/
│   │   ├── account.go
│   │   ├── transaction.go
│   │   └── user.go
│   ├── handler/
│   │   └── http/
│   │       └── transaction_handler.go
│   ├── repository/
│   │   ├── contracts.go
│   │   └── postgres/
│   │       └── transaction_repository.go
│   └── service/
│       ├── transaction_service.go
│       └── transaction_service_test.go
├── migrations/
│   ├── 000001_init_transactions.down.sql
│   └── 000001_init_transactions.up.sql
├── pkg/
│   └── postgres/
│       └── postgres.go
├── Dockerfile
├── docker-compose.yml
├── go.mod
└── README.md
```

## Миграции

В проекте есть SQL миграции для PostgreSQL:

- `migrations/000001_init_transactions.up.sql` — создание таблиц `users`, `accounts`, `transactions`, индексов и foreign keys
- `migrations/000001_init_transactions.down.sql` — откат схемы и удаление таблиц
