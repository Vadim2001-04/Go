# CashCraft deployment checklist (Ubuntu VM)

This is a practical deployment outline. Replace placeholders with the real VM address and repository URL; do not commit production passwords to Git.

## 1. Connect to the VM

```bash
ssh <user>@<VM_IP>
```

Recommended minimum: Ubuntu 22.04+, 2 vCPU, 2 GB RAM and a public IP.

## 2. Install Docker Engine and Compose plugin

Follow Docker's official Ubuntu installation instructions. Verify:

```bash
docker --version
docker compose version
```

Optionally allow the current user to run Docker without sudo, then reconnect:

```bash
sudo usermod -aG docker "$USER"
```

## 3. Clone the project and configure environment

```bash
git clone <REPOSITORY_URL> cashcraft
cd cashcraft
cp .env.example .env
```

Edit `.env`. Use a strong unique `POSTGRES_PASSWORD`; restrict database and Redis ports from public access. The Compose file only needs the Gateway port exposed for normal remote use.

## 4. Apply migrations

```bash
docker compose up -d db redis
```

Wait for PostgreSQL health, then run Goose from the project root with a DATABASE_URL that reaches the published database port:

```bash
export DATABASE_URL="postgres://<POSTGRES_USER>:<POSTGRES_PASSWORD>@127.0.0.1:5432/<POSTGRES_DB>?sslmode=disable"
make migrate-up
```

## 5. Start the services

```bash
docker compose up -d --build
docker compose ps
docker compose logs --tail=100 ledger gateway
```

Expected processes: PostgreSQL, Redis, Ledger gRPC on port 50051 inside the Compose network, and Gateway HTTP on port 8080.

## 6. Configure firewall

If UFW is enabled, expose the HTTP port only. Do not expose PostgreSQL, Redis or the internal Ledger gRPC port publicly.

```bash
sudo ufw allow 8080/tcp
sudo ufw status
```

For production, put a TLS reverse proxy in front of Gateway and restrict access further as appropriate.

## 7. Verify from the VM and from outside

```bash
curl -i http://127.0.0.1:8080/ping
curl -i http://127.0.0.1:8080/ready
curl -i http://127.0.0.1:8080/api/budgets
```

From your workstation:

```bash
curl -i http://<VM_IP>:8080/ping
```

## 8. Update and stop

```bash
git pull
docker compose up -d --build
docker compose ps
```

Stop without deleting persisted database data:

```bash
docker compose down
```

`docker compose down -v` deletes the PostgreSQL volume and should only be used when data loss is intended.
