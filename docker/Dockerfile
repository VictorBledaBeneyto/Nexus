# ── Build stage ───────────────────────────────────────────────────────────────
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Download dependencies first so they can be cached
COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w" \
    -o /pulsar-server \
    ./cmd/server

# ── Runtime stage ──────────────────────────────────────────────────────────────
FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /pulsar-server ./pulsar-server
COPY migrations ./migrations

EXPOSE 8080

ENTRYPOINT ["./pulsar-server"]
