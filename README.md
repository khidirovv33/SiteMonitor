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
JWT_SECRET=your_secure_jwt_secret
```

Use your own credentials and verify the required variables against the application configuration before starting the services.

**Never commit your `.env` file or expose passwords, JWT secrets, or access tokens.**

### 3. Start the application

Build and start the containers:

```bash
docker compose up -d --build
```

Check running containers:

```bash
docker compose ps
```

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
