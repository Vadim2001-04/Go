# CashCraft — система аналитики личных трат

Это мой итоговый проект по курсу Go. Я сделал его как небольшую микросервисную систему для учёта личных финансов: можно добавлять транзакции, задавать бюджеты по категориям, смотреть отчёты за период и работать с данными через Google Таблицы.

Основной интерфейс проекта — Google Sheets. Таблица отправляет данные в HTTP API, а дальше Gateway общается с внутренними сервисами по gRPC.

## Что умеет приложение

- регистрация и вход пользователя;
- выдача JWT-токена и проверка авторизации на прикладных HTTP-эндпоинтах;
- добавление и просмотр транзакций;
- создание и просмотр бюджетов по категориям;
- проверка бюджета перед сохранением новой транзакции; проверка и запись выполняются атомарно, чтобы параллельные запросы не могли обойти лимит;
- отчёт по расходам за выбранный период;
- расчёт процента использования бюджета по каждой категории;
- CSV-импорт транзакций с проверкой данных и отчётом об ошибках;
- CSV-экспорт транзакций;
- конкурентный bulk-импорт через worker pool;
- кэширование отчётов в Redis с TTL;
- интеграция с Google Таблицами через Google Apps Script.

## Архитектура

В проекте три отдельных сервиса:

```text
                   Google Sheets
                         |
                    Apps Script
                         |
                         v
                 HTTP / JSON API
                         |
                         v
                +----------------+
                |    Gateway     |
                |                |
                | HTTP handlers  |
                | JWT middleware |
                | OpenAPI        |
                +----------------+
                    |        |
                 gRPC       gRPC
                    |        |
          +---------+        +---------+
          v                            v
   +-------------+              +-------------+
   |    Ledger   |              |     Auth    |
   |             |              |             |
   | Transactions|              | Register    |
   | Budgets     |              | Login       |
   | Reports     |              | JWT issue   |
   | CSV / Bulk  |              | Passwords   |
   +-------------+              +-------------+
          |                            |
          +-------------+--------------+
                        |
                        v
                 +-------------+
                 | PostgreSQL  |
                 |             |
                 | expenses    |
                 | budgets     |
                 | users       |
                 +-------------+

                  Ledger <--> Redis
                         |
                    Report cache
```

### Gateway

Внешняя точка входа. Принимает HTTP-запросы, проверяет JWT, валидирует входные данные на уровне HTTP-контракта, вызывает Auth или Ledger по gRPC и возвращает JSON/CSV-ответ.

### Auth

Отдельный gRPC-сервис регистрации и авторизации. При регистрации проверяется email, пароль должен содержать от 10 до 72 байт. Пароли хранятся только в виде bcrypt-хешей. При успешной регистрации или входе сервис выдаёт подписанный JWT с ограниченным временем жизни.

### Ledger

Основной бизнес-сервис. Здесь находятся операции с транзакциями и бюджетами, проверка лимитов, формирование отчётов, CSV и bulk-импорт. Для хранения используется PostgreSQL, для кэширования отчётов — Redis.

### Изоляция данных пользователей

Каждая транзакция и каждый бюджет привязаны к пользователю. После проверки JWT Gateway передаёт ID пользователя во внутренние gRPC-вызовы через metadata `x-cashcraft-user-id`. Ledger извлекает его interceptor'ом и использует при каждом запросе к PostgreSQL. Поэтому пользователь видит только свои бюджеты, транзакции и отчёты. Ключ Redis также включает ID пользователя — кэш одного аккаунта не может быть возвращён другому. Для одновременных расходов и изменения лимита Ledger использует PostgreSQL advisory lock по паре «пользователь + категория»: проверка суммы и вставка транзакции проходят в одной SQL-транзакции.

При переходе с предыдущих домашних заданий миграция создаёт технического пользователя `legacy` и относит к нему уже существующие записи. У него нет рабочего пароля, поэтому старые данные не смешиваются с данными новых аккаунтов.

### PostgreSQL и Redis

PostgreSQL хранит пользователей, бюджеты и транзакции. Структура базы создаётся миграциями Goose. Redis используется для хранения готовых отчётов на 30 секунд, чтобы не выполнять одинаковые расчёты при каждом запросе.

## Структура репозитория

```text
.
├── auth/
│   ├── cmd/auth/                 # запуск Auth
│   ├── domain/                   # пользователь и доменные ошибки
│   ├── gen/auth/v1/              # Go-контракт Auth gRPC
│   ├── internal/
│   │   ├── grpcserver/           # gRPC handlers
│   │   ├── repository/postgres/  # пользователи в PostgreSQL
│   │   └── service/              # регистрация и вход
│   ├── proto/auth/v1/            # auth.proto
│   └── token/                    # выпуск и проверка JWT
├── gateway/
│   ├── internal/
│   │   ├── api/                  # HTTP handlers и DTO
│   │   └── auth/                 # JWT middleware
│   ├── main.go
│   └── Dockerfile
├── ledger/
│   ├── app/                      # инициализация зависимостей
│   ├── cmd/ledger/               # запуск Ledger
│   ├── domain/                   # модели и контракты
│   ├── gen/ledger/v1/             # Go-контракт Ledger gRPC
│   ├── internal/repository/
│   │   ├── postgres/
│   │   └── redis/
│   ├── migrations/               # миграции Goose
│   ├── service/                  # бизнес-логика
│   └── transport/grpcserver/     # gRPC handlers
├── proto/
│   └── ledger/v1/ledger.proto    # Ledger gRPC contract
├── integrations/
│   ├── google-sheets/
│   │   ├── Code.gs               # Google Apps Script
│   │   └── CashCraft-template.xlsx # шаблон Google Таблицы
│   └── samples/transactions.csv  # пример CSV для импорта
├── docs/
│   ├── openapi.yaml              # HTTP API contract
│   └── deployment.md             # развёртывание на VPS
├── deploy/
│   └── migrate.Dockerfile
├── docker-compose.yml
├── go.work
├── Makefile
└── .env.example
```

## Технологии

- Go 1.23
- net/http
- gRPC и Protocol Buffers
- PostgreSQL
- Redis
- Goose
- JWT (HS256)
- bcrypt
- Docker и Docker Compose
- Google Sheets и Google Apps Script
- OpenAPI 3.0

## Запуск проекта

Для запуска нужны Docker Engine и Docker Compose plugin. Для локальной разработки также понадобятся Go 1.23+, `protoc`, плагины Go для protobuf и Goose.

### 1. Подготовить настройки

Скопировать пример переменных окружения:

```bash
cp .env.example .env
```

Сгенерировать секрет для JWT:

```bash
openssl rand -hex 32
```

Полученное значение вставить в `JWT_SECRET` в `.env`. Также обязательно поменять `POSTGRES_PASSWORD`.

В `.env` находятся настройки базы данных, Redis, публичного HTTP-порта и JWT. Файл `.env` не нужно коммитить в Git.

### 2. Запустить весь стенд

```bash
docker compose up -d --build
```

Compose поднимет PostgreSQL и Redis, дождётся их готовности, применит миграции Goose, после этого запустит Auth и Ledger, а затем Gateway.

Проверить состояние контейнеров:

```bash
docker compose ps
```

Посмотреть логи:

```bash
docker compose logs -f auth ledger gateway
```

Остановить проект:

```bash
docker compose down
```

Чтобы удалить ещё и данные PostgreSQL/Redis, можно выполнить:

```bash
docker compose down -v
```

Эта команда удаляет тома с данными, поэтому использовать её нужно только если данные больше не нужны.

### 3. Проверить готовность

```bash
curl -i http://localhost:8080/ping
curl -i http://localhost:8080/ready
```

`/ping` проверяет, что Gateway отвечает. `/ready` дополнительно проверяет доступность Auth и Ledger.

## Работа с API

Полная спецификация находится в `docs/openapi.yaml`. Её можно открыть в Swagger Editor или подключить к Swagger UI.

Все прикладные эндпоинты, кроме регистрации, входа и health-check, требуют JWT. Ошибки HTTP API возвращаются в едином JSON-формате `{"error":"..."}`. Основные соответствия статусов: `InvalidArgument` → 400, превышение бюджета (`FailedPrecondition`) → 409, истёкший gRPC deadline → 504, внутренняя ошибка → 500. Токен передаётся в заголовке:

```text
Authorization: Bearer <access_token>
```

### 1. Зарегистрировать пользователя

```bash
curl -i -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "my-strong-password"
  }'
```

В ответе будет `access_token`. Сохранить его для следующих запросов.

### 2. Войти в систему

```bash
curl -i -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "my-strong-password"
  }'
```

### 3. Создать бюджет

```bash
curl -i -X POST http://localhost:8080/api/budgets \
  -H "Authorization: Bearer <access_token>" \
  -H "Content-Type: application/json" \
  -d '{
    "category": "food",
    "limit": 5000
  }'
```

Повторное создание бюджета для той же категории обновляет лимит.

### 4. Добавить транзакцию

```bash
curl -i -X POST http://localhost:8080/api/transactions \
  -H "Authorization: Bearer <access_token>" \
  -H "Content-Type: application/json" \
  -d '{
    "amount": 450,
    "category": "food",
    "description": "Lunch",
    "date": "2026-11-29"
  }'
```

Если новая транзакция превысит установленный бюджет, Ledger вернёт gRPC `FailedPrecondition`, а Gateway преобразует его в HTTP 409. Запись в таком случае не создаётся.

### 5. Получить транзакции и бюджеты

```bash
curl -i http://localhost:8080/api/transactions \
  -H "Authorization: Bearer <access_token>"

curl -i http://localhost:8080/api/budgets \
  -H "Authorization: Bearer <access_token>"
```

### 6. Получить отчёт

```bash
curl -i "http://localhost:8080/api/reports/summary?from=2026-11-01&to=2026-11-30" \
  -H "Authorization: Bearer <access_token>"
```

В отчёте есть общий расход, суммы по категориям и `budget_progress` — лимит, потраченная сумма и процент использования бюджета.

Если повторить запрос с тем же периодом в течение 30 секунд, результат будет взят из Redis. В логах Ledger видны сообщения `report cache miss` и `report cache hit`.

### 7. Импорт и экспорт CSV

Экспорт:

```bash
curl -L "http://localhost:8080/api/transactions/export.csv" \
  -H "Authorization: Bearer <access_token>" \
  -o transactions.csv
```

Формат CSV для импорта:

```csv
amount,category,description,date
450,food,Lunch,2026-11-29
120,transport,Bus,2026-11-29
```

Импорт:

```bash
curl -i -X POST http://localhost:8080/api/transactions/import.csv \
  -H "Authorization: Bearer <access_token>" \
  -H "Content-Type: text/csv" \
  --data-binary @transactions.csv
```

Импорт поддерживает до 5000 строк и файл размером до 10 МБ. Результат содержит количество принятых и отклонённых записей, а также ошибки по индексам строк.

### 8. Bulk-импорт через JSON

```bash
curl -i -X POST "http://localhost:8080/api/transactions/bulk?workers=4" \
  -H "Authorization: Bearer <access_token>" \
  -H "Content-Type: application/json" \
  -d '[
    {"amount": 100, "category": "food", "description": "Coffee", "date": "2026-11-29"},
    {"amount": 250, "category": "transport", "description": "Taxi", "date": "2026-11-29"}
  ]'
```

В Ledger используется worker pool. Результат собирается одним обработчиком, поэтому счётчики и список ошибок не изменяются конкурентно из нескольких горутин. Отмена запроса передаётся через `context`.

## Google Таблицы

Для интеграции подготовлены скрипт `integrations/google-sheets/Code.gs` и файл-шаблон `integrations/google-sheets/CashCraft-template.xlsx`. Шаблон можно загрузить на Google Drive и открыть через Google Таблицы, после чего подключить Apps Script.

В таблице используются два листа:

- `Transactions` — дата, сумма, категория, описание и статус отправки;
- `Report` — период отчёта, общий расход, суммы по категориям и процент использования бюджетов.

### Подключение

1. Создать Google Таблицу.
2. Открыть **Расширения → Apps Script**.
3. Скопировать содержимое `integrations/google-sheets/Code.gs` в редактор.
4. В настройках проекта Apps Script открыть **Project Settings → Script Properties**.
5. Добавить свойства:
   - `CASHCRAFT_API_URL` — публичный HTTPS-адрес Gateway, например `https://cashcraft.example.com`;
   - `CASHCRAFT_EMAIL` — email пользователя CashCraft;
   - `CASHCRAFT_PASSWORD` — пароль пользователя CashCraft.
6. Сохранить проект и перезагрузить таблицу.
7. В меню появится пункт **CashCraft**. Сначала выбрать `Prepare sheets`.

Скрипт поддерживает две основные операции:

- `Send selected transaction` — отправляет выбранную строку листа Transactions в API;
- `Refresh report` — запрашивает отчёт за даты из ячеек B1 и B2 листа Report и записывает результат обратно в таблицу.

JWT получается через `/api/auth/login` и сохраняется в Script Properties до истечения срока действия. Пароль не хранится в ячейках таблицы.

Для реального удалённого использования Gateway должен быть доступен по HTTPS. Не стоит публиковать HTTP API с паролями и JWT через обычный незашифрованный HTTP.

## Развёртывание на VPS

Пошаговая инструкция для Ubuntu, HTTPS через Caddy и настройки firewall находится в [`docs/deployment.md`](docs/deployment.md). В Compose Gateway привязан к localhost, поэтому для публичного доступа используется reverse proxy с TLS.

## Тесты и покрытие

Тесты разделены по Go-модулям:

```bash
cd auth && go test -race ./...
cd ../ledger && go test -race ./...
cd ../gateway && go test -race ./...
```

Из корня проекта можно выполнить:

```bash
make test
```

Сформировать отчёт покрытия:

```bash
make coverage
```

Команда создаёт отдельные профили в `coverage/` и общий файл `cover.out`. Посмотреть покрытие можно так:

```bash
go tool cover -html=cover.out
```

В проекте есть table-driven проверки доменных моделей, тесты бизнес-логики, JWT, middleware, HTTP-обработчиков, CSV и кэширования. Интеграционный запуск с настоящей PostgreSQL/Redis выполняется через Docker Compose.

## Protobuf и gRPC

Исходные контракты находятся здесь:

- `ledger/proto/ledger/v1/ledger.proto`;
- `auth/proto/auth/v1/auth.proto`.

Установить генераторы:

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.35.2
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1
```

Установить `protoc` и выполнить из корня проекта:

```bash
make proto
```

Сгенерированный код находится в `ledger/gen/ledger/v1` и `auth/gen/auth/v1`.

## Полезные команды Makefile

| Команда | Что делает |
|---|---|
| `make build` | Собирает Auth, Ledger и Gateway |
| `make test` | Запускает тесты с race detector |
| `make coverage` | Создаёт `cover.out` и показывает покрытие |
| `make compose-up` | Собирает образы и запускает весь стенд |
| `make compose-down` | Останавливает Compose |
| `make logs` | Показывает логи всех сервисов |
| `make migrate-up` | Применяет миграции к локальной БД |
| `make migrate-down` | Откатывает последнюю миграцию |
| `make proto` | Генерирует Go-код из protobuf |
| `make fmt` | Форматирует Go-код |
| `make vet` | Запускает `go vet` |

Для `make migrate-up` и `make migrate-down` Goose должен быть установлен локально, а `DATABASE_URL` в `.env` должен указывать на опубликованный порт PostgreSQL.

## Что важно при проверке проекта

Я бы проверял работу в таком порядке:

1. Запустить `docker compose up -d --build` и убедиться, что все шесть сервисов/контейнеров имеют ожидаемое состояние.
2. Проверить `/ping` и `/ready`.
3. Зарегистрировать пользователя и получить JWT.
4. Создать бюджет, добавить несколько транзакций и проверить, что превышение лимита возвращает 409.
5. Получить отчёт два раза подряд и посмотреть в логах Ledger cache miss и cache hit.
6. Проверить CSV-импорт и CSV-экспорт.
7. Повторить добавление транзакции и получение отчёта через Google Таблицу.
8. Запустить `make test` и `make coverage`.

Так можно пройтись по основным требованиям задания и показать не только код, но и сам сценарий работы приложения.
