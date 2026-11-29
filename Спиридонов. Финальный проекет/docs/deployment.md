# Развёртывание CashCraft на VPS

Эта инструкция для Ubuntu 22.04+ с публичным IP-адресом. Для Google Таблиц нужен публичный HTTPS-адрес Gateway.

## 1. Подготовить сервер

Подключиться по SSH:

```bash
ssh <user>@<SERVER_IP>
```

Обновить систему и установить Docker Engine с Compose plugin по официальной инструкции Docker для Ubuntu. Проверить:

```bash
docker --version
docker compose version
```

## 2. Получить проект

```bash
git clone <REPOSITORY_URL> cashcraft
cd cashcraft
cp .env.example .env
```

В `.env` задать уникальный пароль PostgreSQL и JWT_SECRET. Секрет можно сгенерировать так:

```bash
openssl rand -hex 32
```

Не отправлять `.env` в Git и не публиковать внутренние порты PostgreSQL, Redis, Auth или Ledger.

## 3. Запустить приложение

```bash
docker compose up -d --build
docker compose ps
docker compose logs -f auth ledger gateway
```

Миграции применяются отдельным контейнером `migrate` до запуска Auth и Ledger. Если миграция завершилась с ошибкой, зависимые сервисы не стартуют.

Gateway опубликован только на `127.0.0.1:8080`. Это сделано намеренно: наружу должен смотреть HTTPS reverse proxy, а не внутренние сервисы.

## 4. Настроить HTTPS через Caddy

Установить Caddy на хост по официальной инструкции и создать `/etc/caddy/Caddyfile`:

```caddyfile
api.example.com {
    reverse_proxy 127.0.0.1:8080
}
```

Заменить `api.example.com` на свой домен и направить DNS A/AAAA-запись на IP сервера. После этого перезапустить Caddy:

```bash
sudo systemctl reload caddy
```

Caddy автоматически получает и обновляет TLS-сертификат Let's Encrypt. Для этого домен должен указывать на сервер, а входящие порты 80 и 443 должны быть доступны.

## 5. Настроить firewall

Открыть SSH и HTTP/HTTPS. Не открывать PostgreSQL 5432, Redis 6379, Ledger gRPC 50051 и Auth gRPC 50052:

```bash
sudo ufw allow OpenSSH
sudo ufw allow 80/tcp
sudo ufw allow 443/tcp
sudo ufw enable
sudo ufw status
```

## 6. Проверить API

```bash
curl -i https://api.example.com/ping
curl -i https://api.example.com/ready
```

Затем зарегистрировать пользователя и проверить защищённый запрос. Примеры есть в корневом `README.md`.

## 7. Обновить приложение

```bash
cd cashcraft
git pull
docker compose up -d --build
docker compose ps
```

Остановить сервисы:

```bash
docker compose down
```

Удаление данных:

```bash
docker compose down -v
```

Последняя команда удаляет тома PostgreSQL и Redis. Использовать её только если данные действительно больше не нужны.
