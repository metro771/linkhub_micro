# build stage
FROM golang:1.24 AS builder
WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o auth ./cmd/api/main.go

# run stage
FROM debian:bookworm-slim
WORKDIR /app

# Копируем бинарник и .env
COPY --from=builder /app/auth .
COPY .env .

# ⚠️ Добавляем миграции внутрь контейнера
COPY migrations ./migrations

# Устанавливаем goose (утилита миграций)
RUN apt-get update && apt-get install -y wget ca-certificates \
    && wget -qO /usr/local/bin/goose https://github.com/pressly/goose/releases/latest/download/goose_linux_x86_64 \
    && chmod +x /usr/local/bin/goose

EXPOSE 50051

# Команда запуска: применяем миграции перед стартом
CMD goose -dir ./migrations postgres "postgres://metro:secret_pass@auth_postgres:5432/auth_db?sslmode=disable" up && ./auth
