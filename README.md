# Aresta

Specialized intelligence, ready to act.

Aresta is a self-hosted platform for creating and running specialized AI agents.

## Status

Aresta is under active development. The project is not production-ready yet.

## Stack

- Go
- templ
- HTMX
- PostgreSQL
- Ollama

## Requirements

- Go 1.26+
- Docker and Docker Compose
- Node.js and npm, for the Bruno API test CLI

## Local development

Start PostgreSQL:

```bash
make db-up
```

Apply database migrations:

```bash
make migrate-up
```

Install Go dependencies and generate the templ files:

```bash
go mod download
make generate
```

Start the application:

```bash
make run
```

The application will be available at <http://127.0.0.1:8080>.

## API healthchecks

Liveness:

```bash
curl http://127.0.0.1:8080/api/health
```

Readiness:

```bash
curl http://127.0.0.1:8080/api/health/ready
```

## API contract tests

Install the Bruno CLI:

```bash
npm install -g @usebruno/cli
```

Run the local API contract tests:

```bash
make api-test
```

Generate a JUnit report:

```bash
make api-test-ci
```

The API test collection is stored in `api-tests/` and is versioned with the project.

## Build

```bash
make build
```

## License

Aresta Core is licensed under the GNU Affero General Public License v3.0. See [LICENSE](LICENSE).

The Aresta name, logo, and visual identity are not granted under the software license. See [TRADEMARKS.md](TRADEMARKS.md) for the planned trademark policy.

## Contributing

Contributions are welcome. Please read [CONTRIBUTING.md](CONTRIBUTING.md) before opening a pull request.

## Security

Please do not report security vulnerabilities in public issues. See [SECURITY.md](SECURITY.md).
