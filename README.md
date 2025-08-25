# go-job-tracker-api

Minimal starter for a Job Tracker REST API in Go with:
- Gin HTTP server
- Postgres (pgx)
- JWT auth (access + refresh with rotation & hashing)
- Clean(ish) package layout: domain/usecase/adapters/platform

## Quick start

```bash
# 1) Start Postgres
docker compose up -d

# 2) Create .env
cp .env.example .env

# 3) Apply migrations
psql "$DATABASE_URL" -f migrations/001_init.sql

# 4) Run
go run ./cmd/api
```

Default dev ports:
- API: http://localhost:8080
- Postgres: localhost:5432 (user: postgres / password: postgres, db: jobtracker)

## Endpoints (initial)
- `POST /v1/auth/register`  (email, password)
- `POST /v1/auth/login`     (email, password)
- `POST /v1/auth/refresh`   (refreshToken)
- `POST /v1/auth/logout`    (uses cookie or body refreshToken)
- `GET  /v1/health`         (healthcheck)
- `GET  /v1/me`             (protected; returns your profile id/email)

## Next steps
- Add sqlc for typed queries (keep pgx for now)
- Implement CRUD for companies, jobs, applications, contacts
- Add pagination/filtering helpers
- Add OpenAPI spec and CI
```
