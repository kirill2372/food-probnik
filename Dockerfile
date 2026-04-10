# ---------- STAGE 1: BUILD ----------
FROM golang:1.25-alpine AS builder

WORKDIR /app

# копируем зависимости
COPY go.mod go.sum ./
RUN go mod download

# копируем проект
COPY . .

# собираем бинарник
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o app ./cmd/app/main.go


# ---------- STAGE 2: RUNTIME ----------
FROM alpine:3.20

WORKDIR /app

# копируем бинарник из builder
COPY --from=builder /app/app .

# открываем порт
EXPOSE 8080

# запускаем приложение
CMD ["./app"]