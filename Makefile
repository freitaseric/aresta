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