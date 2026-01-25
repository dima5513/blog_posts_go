FROM golang:1.25.6-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY ../ .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-s -w" -o app ./cmd/

FROM alpine:3.19

WORKDIR /app

# Копируем приложение
COPY --from=builder /app/app .

CMD ["./app"]