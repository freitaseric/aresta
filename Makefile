.PHONY: generate fmt vet test build run check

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