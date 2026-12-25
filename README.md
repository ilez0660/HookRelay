# HookRelay

Backend-сервис приёма событий и доставки webhook-запросов на HTTP endpoints.

## Запуск

```bash
cp .env.example .env
docker compose up --build
```

API будет доступен на `http://localhost:8080`. PostgreSQL инициализируется автоматически миграцией при старте приложения.

Остановка: `Ctrl+C` или `docker compose down`. Данные БД сохраняются в Docker volume `postgres_data`.

## Быстрый сценарий

### 1. Регистрация

```bash
curl -X POST localhost:8080/api/v1/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"email":"dev@example.com","password":"password123"}'
```

Сохраните `token` из ответа. Для всех следующих запросов используйте `Authorization: Bearer <token>`.

### 2. Создать endpoint

```bash
curl -X POST localhost:8080/api/v1/endpoints \
  -H 'Authorization: Bearer TOKEN' -H 'Content-Type: application/json' \
  -d '{"url":"https://webhook.site/your-id","description":"Test receiver"}'
```

Ответ содержит `secret`. Сохраните его: он используется для проверки подписи `X-HookRelay-Signature`.

### 3. Отправить событие

```bash
curl -X POST localhost:8080/api/v1/events \
  -H 'Authorization: Bearer TOKEN' -H 'Content-Type: application/json' \
  -d '{"event_type":"order.created","payload":{"order_id":152,"amount":2500}}'
```

Сервис атомарно сохраняет событие и создаёт delivery для каждого активного endpoint пользователя.

### 4. История доставок

```bash
curl localhost:8080/api/v1/deliveries -H 'Authorization: Bearer TOKEN'
curl localhost:8080/api/v1/deliveries/1 -H 'Authorization: Bearer TOKEN'
```

Повторно поставить доставку в очередь:

```bash
curl -X POST localhost:8080/api/v1/deliveries/1/retry -H 'Authorization: Bearer TOKEN'
```

## API

| Method | Path | Назначение |
|---|---|---|
| POST | `/api/v1/auth/register` | Регистрация |
| POST | `/api/v1/auth/login` | Авторизация |
| POST | `/api/v1/endpoints` | Создать endpoint |
| GET | `/api/v1/endpoints` | Список endpoints |
| GET | `/api/v1/endpoints/{id}` | Endpoint по ID |
| DELETE | `/api/v1/endpoints/{id}` | Удалить endpoint |
| POST | `/api/v1/events` | Принять событие |
| GET | `/api/v1/events/{id}` | Получить событие |
| GET | `/api/v1/deliveries` | История доставок |
| GET | `/api/v1/deliveries/{id}` | Доставка и история попыток |
| POST | `/api/v1/deliveries/{id}/retry` | Ручной повтор |

Все маршруты, кроме регистрации и авторизации, требуют Bearer token.

## Как устроена доставка

- Worker Pool запускает несколько goroutine.
- Каждый Worker атомарно забирает задачу в короткой транзакции через `FOR UPDATE SKIP LOCKED`.
- Задача переводится в `processing` до выполнения сетевого запроса.
- HTTP 2xx означает `delivered`; остальные ответы и сетевые ошибки считаются неуспехом.
- Максимум 5 попыток; задержки перед следующими попытками: 1, 2, 4, 8 секунд.
- После пятой неудачи статус становится `failed`.
- Каждая попытка записывается в `delivery_attempts`.
- При запуске приложения зависшие `processing` старше двух минут возвращаются в `pending`.

Подпись вычисляется как HMAC-SHA256 от точного тела исходящего HTTP-запроса и `secret` endpoint. Результат в hex передаётся в `X-HookRelay-Signature`.

## Разработка локально

Требуется Go 1.26+ и PostgreSQL 16+.

```bash
go mod download
go test ./...
go run ./cmd/api
```

Переменные окружения описаны в `.env.example`.

## Структура

```text
cmd/api                 точка входа
internal/config         конфигурация
internal/domain         модели
internal/feature/hookrelay/
  repository/           PostgreSQL и транзакции
  service/              бизнес-логика
  transport/http/       HTTP API, handlers, middleware и responses
internal/worker         конкурентная доставка
migrations              SQL migrations
```

## Важные ограничения

Это компактная портфолио-реализация. В production перед публичным развёртыванием следует дополнить её SSRF-защитой для пользовательских URL (включая проверку DNS/IP и защиту от redirect на private IP), rate limiting, ротацией/отзывом токенов, pagination, метриками и политикой retention. Endpoint URL должен считаться недоверенным вводом.
