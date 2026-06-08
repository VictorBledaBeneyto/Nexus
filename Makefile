.PHONY: dev build test test-integration migrate-up migrate-down proto lint bench clean

# ── Development ───────────────────────────────────────────────────────────────

dev:
	docker compose up --build

# ── Build ─────────────────────────────────────────────────────────────────────

build:
	go build -ldflags="-s -w" -o bin/pulsar-server ./cmd/server
	go build -ldflags="-s -w" -o bin/pulsar-migrate ./cmd/migrate

# ── Tests ─────────────────────────────────────────────────────────────────────

test:
	go test ./... -race -count=1

test-integration:
	go test ./... -tags integration -race -count=1 -timeout 120s

bench:
	go test -bench=. -benchmem ./...

# ── Database migrations ───────────────────────────────────────────────────────

migrate-up:
	go run ./cmd/migrate up

migrate-down:
	go run ./cmd/migrate down

# ── Code generation ───────────────────────────────────────────────────────────

proto:
	protoc \
	  --go_out=. \
	  --go_opt=paths=source_relative \
	  pkg/proto/pulsar.proto

# ── Lint ──────────────────────────────────────────────────────────────────────

lint:
	golangci-lint run ./...

# ── Misc ──────────────────────────────────────────────────────────────────────

clean:
	rm -rf bin/
