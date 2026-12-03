# Mikasa Movies

A full-stack movie discovery and recommendation service built with Go, PostgreSQL, GORM, Next.js, TypeScript, and Tailwind CSS.

## What is included

- Go REST API for movies, genres, health checks, and genre-based recommendations.
- GORM-managed PostgreSQL schema and a small starter catalog seeded on first launch.
- Responsive Next.js interface with search, genre filters, ratings, and recommendation shelves.
- Docker Compose setup for running the complete stack locally.

## Run with Docker Compose

1. Copy `.env.example` to `.env` if you want to customize settings.
2. Start the stack:

   ```sh
   docker compose up --build
   ```

3. Open the frontend at [http://localhost:3000](http://localhost:3000). The API health check is at [http://localhost:8080/api/v1/health](http://localhost:8080/api/v1/health).

The database is initialized and the starter catalog is inserted automatically. PostgreSQL data is stored in the `postgres_data` volume.

## Run services separately

### API

Requires Go 1.23+ and PostgreSQL.

```sh
cd api
go mod download
```

Set `DATABASE_URL` to a PostgreSQL connection string, then run:

```sh
go run ./cmd/server
```

The API listens on `:8080` by default. `CORS_ORIGINS` is a comma-separated list and defaults to `http://localhost:3000`.

### Frontend

Requires Node.js 20.9+.

```sh
cd web
npm install
npm run dev
```

Set `NEXT_PUBLIC_API_URL` to the API base URL (default `http://localhost:8080/api/v1`) in `web/.env.local` if needed.

## API

All endpoints are prefixed with `/api/v1`.

| Method | Endpoint | Description |
| --- | --- | --- |
| `GET` | `/health` | API and database health |
| `GET` | `/movies` | Movie catalog; accepts `q`, `genre`, and `sort` (`rating`, `year`, or `title`) |
| `GET` | `/movies/{id}` | Movie details |
| `GET` | `/genres` | Available genres |
| `GET` | `/recommendations` | Highest-rated recommendations; accepts `genre` and `limit` |

The initial catalog is demo content intended to make a local installation useful immediately. Replace the seed data or connect a licensed movie metadata provider when deploying a production catalog.
