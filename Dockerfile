# Этап 1: сборка приложения
FROM golang:1.27.0 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o sitemonitor ./cmd/api

# Этап 2: запуск приложения
FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/sitemonitor .

EXPOSE 8080

CMD ["./sitemonitor"]