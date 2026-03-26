# Transaction Aggregator

Базовый backend-каркас на Go для REST API сервиса агрегации транзакций.

## Структура проекта

```text
transaction-aggregator/
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   ├── app/
│   │   └── app.go
│   ├── domain/
│   │   ├── account.go
│   │   ├── transaction.go
│   │   └── user.go
│   ├── config/
│   │   └── config.go
│   ├── handler/
│   │   └── http/
│   │       └── transaction_handler.go
│   ├── repository/
│   │   ├── contracts.go
│   │   └── postgres/
│   │       └── transaction_repository.go
│   └── service/
│       └── transaction_service.go
├── migrations/
│   └── 000001_init_transactions.sql
├── pkg/
│   └── postgres/
│       └── postgres.go
├── go.mod
└── README.md
```

## Назначение слоев

### `handler`

Внешний HTTP-слой. Принимает запросы, валидирует входные данные на уровне транспорта, вызывает `service` и формирует HTTP-ответ.

### `service`

Слой бизнес-логики. Здесь находятся правила домена: валидация транзакций, сценарии агрегации, orchestration между репозиториями и внешними сервисами.

### `repository`

Слой доступа к данным. Интерфейсы репозиториев задаются отдельно от реализации, а PostgreSQL-реализация лежит в `internal/repository/postgres`.

## Папки

### `cmd/api`

Точка входа приложения: загрузка конфигурации, запуск HTTP-сервера, graceful shutdown.

### `internal/app`

Композиция зависимостей приложения: wiring handler/service/repository, сборка роутера и инфраструктуры.

### `internal/config`

Конфигурация из переменных окружения.

### `internal/domain`

Доменные сущности и структуры фильтрации/агрегации, не зависящие от БД и HTTP.

### `internal/handler/http`

HTTP-обработчики и парсинг query/body для REST API.

### `internal/repository/contracts.go`

Контракты репозиториев, используемые сервисным слоем.

### `internal/repository/postgres`

SQL-реализация репозиториев для PostgreSQL.

### `pkg/postgres`

Переиспользуемый инфраструктурный код подключения к PostgreSQL.

### `migrations`

SQL-миграции схемы базы данных.

## Поток запроса

`HTTP request -> handler -> service -> repository -> PostgreSQL`

## Пример API

- `POST /transactions` - создать транзакцию
- `GET /transactions` - получить список транзакций
- `GET /transactions/aggregate` - получить агрегированную статистику
- `GET /health` - healthcheck

## Доменная модель

- `User` - владелец счетов
- `Account` - счет пользователя в конкретной валюте
- `Transaction` - операция по счету с полями `amount`, `category`, `date`, `type`

## Связи в БД

- `accounts.user_id -> users.id`
- `transactions.account_id -> accounts.id`

## Переменные окружения

- `HTTP_ADDR` - адрес HTTP-сервера, по умолчанию `:8080`
- `POSTGRES_DSN` - строка подключения к PostgreSQL
