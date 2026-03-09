# service-courier

Учебный микросервис курьерской доставки, выполненный в рамках курса Avito по микросервисам на Go.

`service-courier` отвечает за:
- управление курьерами (создание, обновление, получение);
- назначение/снятие курьеров на заказы;
- обработку событий статусов заказов;
- автоматическое освобождение курьеров по дедлайнам доставки.

`service-order` — отдельный учебный сервис, который был выдан авторами курса в готовом виде как инфраструктура для практики. В `service-courier` реализовано взаимодействие с ним по gRPC и через Kafka-события (источник заказов и статусов).

## Что реализовано
- HTTP API для домена курьеров и доставок (`chi`):
  - `POST /courier`
  - `GET /courier/{id}`
  - `GET /couriers`
  - `PUT /courier`
  - `POST /delivery/assign`
  - `POST /delivery/unassign`
  - `HEAD /healthcheck`, `GET /ping`, `GET /metrics`
- Слоистая архитектура:
  - `handler -> service -> repository -> model`
  - отдельный слой `gateway` для внешнего `service-order`
  - отдельные `worker` и `transport` для фоновых задач и Kafka
- Работа с БД PostgreSQL через `pgx/v5` + SQL-миграции (`goose`).
- Синхронная интеграция с `service-order` по gRPC:
  - получение заказов с момента времени (`ListFrom`)
  - проверка актуального статуса заказа (`GetStatus`)
  - ретраи с экспоненциальным backoff.
- Асинхронная интеграция через Kafka:
  - consumer топика `order.status.changed`
  - обработка событий `created/canceled/cancelled/completed`.
- Деградация и устойчивость межсервисного взаимодействия:
  - проверка статуса заказа перед обработкой события (`verify_status`)
  - ретраи gRPC вызовов
  - fallback-модель polling-воркера (включается флагом `ORDER_POLLING_ENABLED`).
- Observability:
  - Prometheus-метрики HTTP запросов и latencies
  - метрика срабатываний rate-limit
  - метрика retry для gateway
  - отдельный `pprof` сервер c ограничением доступа (localhost/basic auth).
- Middleware и эксплуатационные аспекты:
  - structured logging (`slog`)
  - rate limiter (IP/global режим)
  - graceful shutdown по `SIGINT/SIGTERM`.

## Технологии
- Go 1.25
- HTTP: `go-chi/chi`
- PostgreSQL + `pgx/v5`
- SQL builder: `Masterminds/squirrel`
- Миграции: `pressly/goose` (через `make`)
- gRPC + Protobuf (`google.golang.org/grpc`, `protobuf`)
- Kafka: `IBM/sarama`
- Конфиги: `cleanenv` + `.env`
- Метрики: `prometheus/client_golang`
- Тестирование:
  - unit-тесты (`testing`, `gomock`)
  - integration-тесты с `testcontainers-go`
- CI: GitHub Actions (`lint`, `unit-tests`, `integration-tests`)
- Docker / Docker Compose

## Что изучено на курсе и как отражено в проекте
По структуре курса (Go Fundamentals -> создание сервиса -> базы данных -> архитектура -> синхронные/асинхронные коммуникации -> observability -> CI/CD -> профилирование) в проекте отработаны:
- проектирование и сборка микросервиса на Go;
- конкурентность (ticker/worker, фоновые watcher-процессы, graceful lifecycle);
- архитектурное разделение ответственности по слоям;
- работа с PostgreSQL и миграциями;
- синхронные межсервисные вызовы по gRPC;
- асинхронное межсервисное взаимодействие через Kafka;
- тестирование на уровне handler/service/repository + integration;
- базовые практики observability (метрики, pprof, health/readiness);
- локальная контейнерная сборка и автоматизация через CI.

## Быстрый запуск локально
Предполагается, что в корне репозитория уже поднята общая инфраструктура курса (Kafka/Zookeeper и сеть `infrastructure_default`) и доступен `service-order`.

1. Перейти в каталог сервиса:
```bash
cd service-courier
```

2. Настроить окружение:
```bash
cp .env.exampe .env
```
Заполнить `.env` (или использовать текущие значения), особенно:
- `CONFIG_PATH=configs/service/default.yaml`
- `ORDER_SERVICE_HOST=service-order`
- `KAFKA_BROKERS=kafka:9092`

3. Поднять контейнеры сервиса и PostgreSQL:
```bash
docker compose up -d
```

4. Применить миграции:
```bash
make migrate-up
```

5. Запустить приложение:
```bash
go run cmd/service/main.go
```

По умолчанию:
- HTTP API: `http://localhost:8082` (проброс `COURIER_PORT`)
- Prometheus metrics: `http://localhost:8082/metrics`
- pprof: `http://localhost:6060/debug/pprof/`

## Конфигурация
Основные настройки находятся в:
- `configs/service/default.yaml`
- `.env`

Ключевые флаги:
- `KAFKA_ENABLED` - включение обработки событий из Kafka.
- `ORDER_POLLING_ENABLED` - включение polling-воркера заказов (альтернативный источник).
- `ORDER_GATEWAY_VERIFY_STATUS` - сверка статуса события с текущим статусом в `service-order`.
- `RATE_LIMIT_ENABLED`, `RATE_LIMIT_MODE`, `RATE_LIMIT_RPS`, `RATE_LIMIT_BURST`.
- `PPROF_ENABLED`, `PPROF_USER`, `PPROF_PASSWORD`.

## Тесты
Запуск всех тестов:
```bash
go test ./... -v
```

Интеграционные тесты отдельно:
```bash
go test -tags=integration ./... -v
```

## Observability
- Метрики сервиса доступны на `/metrics`.
- Для локального мониторинга есть отдельный стек в `Grafana/` (Prometheus + Grafana + demo-app):
```bash
cd Grafana
docker compose up -d
```

## Структура каталогов
- `cmd/service` - точка входа.
- `internal/application` - сборка приложения, конфиг, сервер.
- `internal/handler` - HTTP-обработчики.
- `internal/service` - бизнес-логика.
- `internal/repository` - доступ к БД.
- `internal/gateway/order` - gRPC клиент `service-order`.
- `internal/transport/kafka` - Kafka consumer.
- `internal/worker` - фоновые воркеры.
- `migrations` - SQL-миграции.
- `pkg` - middleware/logger/ratelimiter/proto.

## Примечание
Проект учебный, но в нём применены практики, близкие к production-подходам: изоляция слоёв, наблюдаемость, тестируемость и устойчивость межсервисных вызовов.
