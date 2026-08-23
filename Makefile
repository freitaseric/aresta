DATABASE_URL ?= postgres://aresta:aresta_dev@127.0.0.1:5432/aresta?sslmode=disable

export ARESTA_DATABASE_URL := $(DATABASE_URL)

.PHONY: dev generate fmt vet test build run check

dev:
	go tool templ generate \
		--watch \
		--proxy="http://127.0.0.1:8080" \
		--cmd="go run ./cmd/server"

generate:
	go tool templ generate

fmt:
	go tool templ fmt .
	go fmt ./...

vet:
	go vet ./...

test:
	go test ./...

build: generate
	go build -o bin/aresta ./cmd/server

run: generate
	go run ./cmd/server

check: generate fmt vet test build

db-up:
	docker compose up -d postgres

db-down:
	docker compose down

db-logs:
	docker compose logs -f postgres

migrate-up:
	go tool goose \
		-dir db/migrations \
		postgres \
		"$(DATABASE_URL)" \
		up

migrate-down:
	go tool goose \
		-dir db/migrations \
		postgres \
		"$(DATABASE_URL)" \
		down

migrate-status:
	go tool goose \
		-dir db/migrations \
		postgres \
		"$(DATABASE_URL)" \
		status

sqlc:
	go tool sqlc generate

api-test:
	cd api-tests && bru run \
		--env-file environments/local.bru \
		--bail

api-test-ci:
	mkdir -p tmp
	cd api-tests && bru run \
		--env-file environments/ci.bru \
		--bail \
		--reporter-junit ../tmp/api-tests.xml
