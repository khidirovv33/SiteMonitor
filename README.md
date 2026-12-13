# SiteMonitor

**Website Availability Monitoring Platform**

SiteMonitor is a full-stack website monitoring application built with Go, PostgreSQL, and React. It allows users to monitor their websites, track availability, review monitoring history, and receive notifications about important status changes.

The project focuses on backend architecture, REST API development, database management, authentication, scheduled background tasks, and containerization.

## Features

- **User Authentication** — user registration, login, and JWT-based authentication.
- **Website Management** — add, update, and manage monitored websites.
- **Availability Monitoring** — check website availability using HTTP requests.
- **Response Time Tracking** — measure and store HTTP response times.
- **Monitoring History** — review previous monitoring results.
- **Scheduled Monitoring** — automatically execute monitoring checks.
- **Notifications** — manage notifications related to monitoring events.
- **Dashboard** — view monitoring information through a React-based interface.
- **User Data Isolation** — users can access and manage only their own websites and monitoring data.



## Screenshots

### Dashboard
![Dashboard](screenshots/dashboard.png)

### Website Management
![My Websites](screenshots/websites.png)

### Monitoring History
![Monitoring History](screenshots/history.png)

### Incidents
![Incidents](screenshots/incidents.png)

### Settings
![Settings](screenshots/settings.png)


## Tech Stack

### Backend
- Go
- PostgreSQL
- REST API
- JWT Authentication
- `pgx` PostgreSQL driver

### Frontend
- React
- TypeScript
- Vite
- CSS

### Infrastructure & Tools
- Docker
- Docker Compose
- SQL Migrations
- Git

## Architecture

The backend follows a layered architecture that separates HTTP handling, business logic, and data access.

```text
                 Client
                   |
                   v
              HTTP / REST API
                   |
                   v
                Handler
                   |
                   v
                Service
                   |
                   v
              Repository
                   |
                   v
               PostgreSQL
```

### Main Backend Layers

| Layer | Responsibility |
|---|---|
| Handler | Handles HTTP requests and responses |
| Service | Contains business logic and application rules |
| Repository | Handles database operations |
| Middleware | Provides authentication and request processing |
| Model | Defines application data structures |
| DTO | Defines API request and response structures |

### Project Structure

```text
SiteMonitor/
│
├── cmd/
│   └── api/
│       └── main.go
│
├── internal/
│   ├── app/
│   ├── apperrors/
│   ├── auth/
│   ├── config/
│   ├── dto/
│   ├── handler/
│   ├── middleware/
│   ├── model/
│   ├── repository/
│   └── service/
│       └── monitoring/
│
├── migrations/
│
├── pkg/
│   └── database/
│
├── tests/
│   └── integration/
│       └── repository/
│
├── frontend/
│
├── Dockerfile
├── docker-compose.yaml
├── .dockerignore
├── .gitignore
├── go.mod
└── go.sum
```

## Getting Started

### Prerequisites

Make sure you have installed:

- [Go](https://go.dev/dl/)
- [Docker Desktop](https://www.docker.com/products/docker-desktop/)
- [Git](https://git-scm.com/)

### 1. Clone the repository

```bash
git clone https://github.com/khidirovv33/SiteMonitor.git
cd SiteMonitor
```

### 2. Configure environment variables

Create a `.env` file in the project root.

The application uses environment-based configuration. The main database and authentication settings include:

```env
DB_HOST=postgres
DB_PORT=5432
DB_USER=your_database_user
DB_PASSWORD=your_database_password
DB_NAME=sitemonitor
JWT_SECRET=a_random_string_of_at_least_32_characters
CORS_ORIGINS=http://localhost:5173
```

- `JWT_SECRET` is required and must be at least 32 characters; the API refuses to start otherwise. Generate one with `openssl rand -hex 32`.
- `CORS_ORIGINS` is a comma-separated list of frontend addresses allowed to call the API, for example `https://monitor.example.com`. When it is empty, only `http://localhost:5173` (the Vite dev server) is allowed.

Use your own credentials and verify the required variables against the application configuration before starting the services.

**Never commit your `.env` file or expose passwords, JWT secrets, or access tokens.**

### 3. Start the application

Build and start everything — database, migrations, API and website:

```bash
docker compose up -d --build
```

| Service | Address | What it does |
| --- | --- | --- |
| `web` | http://localhost:3000 | The website (nginx). It forwards `/api/` to the API, so the browser uses one address and needs no CORS setup |
| `api` | http://localhost:8080 | The Go API, started after migrations finish |
| `migrate` | — | Applies `migrations/` and exits |
| `postgres` | localhost:5433 | PostgreSQL 17 |

Check running containers:

```bash
docker compose ps
```

Ports can be changed with `WEB_PORT`, `API_PORT` and `DB_PUBLISHED_PORT` in `.env`. The database is kept in the Docker volume `sitemonitor_postgres_data`; set `POSTGRES_VOLUME` to use a volume you already have. `.env.example` lists every variable.

#### Deploying to a server

1. Install Docker on the server and clone the repository.
2. Create `.env` with a strong `DB_PASSWORD` and a `JWT_SECRET` from `openssl rand -hex 32`.
3. Run `docker compose up -d --build`.
4. Put HTTPS in front of the `web` port (for example Caddy, Traefik or nginx with Let's Encrypt), and keep ports 8080 and 5433 closed in the firewall: the website reaches the API inside Docker.

#### Frontend development

For live reload, run the API (`docker compose up -d api` or `go run ./cmd/api`) and start Vite:

```bash
cd frontend
npm install
npm run dev
```

Vite serves the site on http://localhost:5173 and calls the API at `http://localhost:8080` unless `VITE_API_URL` says otherwise.

### 4. Run tests

To run the Go test suite:

```bash
go test ./...
```

## Testing

The project includes:

- Unit tests for service logic.
- Handler tests.
- Integration tests for repository operations.

Run all Go tests with:

```bash
go test ./...
```

Integration tests run only when `TEST_DATABASE_URL` points at a migrated database named `sitemonitor_test`. They share that database, so run packages one at a time:

```bash
TEST_DATABASE_URL=postgres://user:password@localhost:5433/sitemonitor_test?sslmode=disable go test -p 1 ./...
```

## Continuous integration

GitHub Actions (`.github/workflows/ci.yml`) runs on every pull request and on pushes to `main` and `develop`:

- **Backend:** build, `go vet`, all migrations up, down and up again on PostgreSQL 17, then every Go test including the integration tests.
- **Frontend:** `npm ci`, ESLint, Vitest, then the type check and production build.
- **Docker:** builds both images, starts the whole stack with `docker compose`, and checks that the website and the API behind it answer.

## History API

The history page filters and paginates on the server, so it loads one page however many checks are stored.

| Endpoint | Description |
| --- | --- |
| `GET /check-results/search` | One page of the user's checks, newest first |
| `GET /check-results/export` | The same selection as CSV (up to 50,000 rows) |

Query parameters (all optional):

- `site_id`: one website;
- `result`: `success` or `failed` (a check succeeds on HTTP 2xx/3xx without an error);
- `q`: text in the website name or URL, case-insensitive;
- `from`: only checks from this time on (RFC 3339, e.g. `2026-12-06T10:00:00Z`);
- `page` (from 1) and `page_size` (1–100, default 20); search only.

Response of `/search`:

```json
{
  "items": [{ "id": 1, "site_id": 3, "site_name": "Shop", "site_url": "https://shop.example",
               "status_code": 503, "response_time_ms": 120, "error_message": null,
               "checked_at": "2026-12-13T10:00:00Z" }],
  "total": 27,
  "page": 1,
  "page_size": 20,
  "counts": { "all": 400, "success": 373, "failed": 27 }
}
```

`total` counts the rows matching every filter; `counts` ignores `result` so the UI can show a number on each filter button.

## Summary API

Dashboard, My Websites, Incidents and the sidebar counter use ready-made summaries, so no page downloads the full check history.

| Endpoint | Description |
| --- | --- |
| `GET /stats/sites?recent=36` | The user's websites, each with its latest checks (newest first, `recent` 1–100, default 36) |
| `GET /stats/overview?range=24h` | Uptime over 30 days and average response over 24 hours, each with the previous period; response-time chart for `24h` (hourly), `7d` (6-hour) or `30d` (daily) |
| `GET /incidents?from=&active=true&limit=200` | Incidents (runs of consecutive failed checks) that were still going on after `from` (default: 60 days ago), newest first; `active=true` returns only ongoing ones |

Incidents are found in SQL with window functions. For each website the query starts at its last successful check before `from`, so it does not scan the whole history and an incident that began earlier is still returned in full.

## Database

SiteMonitor uses PostgreSQL to store application data, including:

- Users
- Websites
- Monitoring results
- Notifications
- User settings

Database schema changes are maintained through SQL migration files in the `migrations/` directory.

## Security

The application includes several security-related mechanisms:

- JWT-based authentication.
- User-specific data access.
- Password and secret configuration through environment variables.
- Authentication middleware.
- Git exclusion rules for sensitive local files.

## Project Goals

SiteMonitor was developed to demonstrate practical backend engineering skills, including:

- Building REST APIs with Go.
- Designing layered backend architecture.
- Working with PostgreSQL and SQL migrations.
- Implementing authentication and authorization.
- Developing scheduled background processes.
- Writing unit and integration tests.
- Containerizing applications with Docker.
- Integrating a React frontend with a Go backend.

## Author

**Muhammad Khidirov**

Go Backend Developer

GitHub: [@khidirovv33](https://github.com/khidirovv33)

---

*SiteMonitor — monitoring websites, tracking availability, and building reliable backend systems.*
