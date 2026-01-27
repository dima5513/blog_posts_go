FROM golang:1.25.6-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY ../ .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-s -w" -o app ./cmd/

FROM alpine:3.19

RUN apk add --no-cache postgresql-client wget

RUN wget -O /usr/local/bin/goose https://github.com/pressly/goose/releases/download/v3.18.0/goose_linux_x86_64 && \
    chmod +x /usr/local/bin/goose

WORKDIR /app

COPY --from=builder /app/app .

# Копируем миграции
COPY --from=builder /app/migrations ./migrations

COPY deploy/entrypoint.sh /app/entrypoint.sh
RUN chmod +x /app/entrypoint.sh

ENTRYPOINT ["/app/entrypoint.sh"]
CMD ["./app"]