# Aresta

Inteligência especializada, pronta para agir.

Aresta é uma plataforma para criação e execução de agentes
de inteligência artificial especializados.

## Stack

- Go
- templ
- HTMX
- PostgreSQL
- Ollama

## Requisitos

- Go 1.26+

## Desenvolvimento

```bash
go mod download
go tool templ generate
go run ./cmd/server
```

A aplicação estará disponível em: <http://localhost:8080>

## Build

```bash
go build -o bin/aresta ./cmd/server
```

## Healthcheck

```bash
curl http://localhost:8080/api/health
```
