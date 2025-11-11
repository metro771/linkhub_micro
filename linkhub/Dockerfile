# build stage
FROM golang:1.24 AS builder
WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o linkhub ./cmd/api/main.go

# run stage
FROM debian:bookworm-slim
WORKDIR /app

COPY --from=builder /app/linkhub .
COPY .env .
COPY migrations ./migrations

RUN apt-get update && apt-get install -y wget ca-certificates \
    && wget -qO /usr/local/bin/goose https://github.com/pressly/goose/releases/latest/download/goose_linux_x86_64 \
    && chmod +x /usr/local/bin/goose

EXPOSE 8088

CMD goose -dir ./migrations postgres "postgres://metro:secret_pass@linkhub_postgres:5432/linkhub_db?sslmode=disable" up && ./linkhub
