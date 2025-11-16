# === Stage 1: Build ===
FROM golang:1.24-alpine AS builder
WORKDIR /app

# Устанавливаем git для зависимостей
RUN apk add --no-cache git

# Для Alpine
RUN apk add --no-cache curl

# Копируем модульные файлы и скачиваем зависимости
COPY go.mod go.sum ./
RUN go mod download

# Копируем код агента
COPY agents/cmd ./agents/cmd

# Собираем бинарник агента в корень /app/agent
RUN go build -o /app/agent ./agents/cmd

# === Stage 2: Runtime ===
FROM alpine:latest
WORKDIR /app

# Нужны сертификаты для HTTPS
RUN apk add --no-cache ca-certificates curl

# Копируем бинарник из билд-стадии
COPY --from=builder /app/agent /app/agent

# Команда запуска
CMD ["/app/agent"]
