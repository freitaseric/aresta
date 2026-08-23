# Contributing to Aresta

Thank you for your interest in contributing to Aresta.

## Before you start

Please open an issue before making a substantial change. For small fixes, documentation improvements, and tests, you may open a pull request directly.

## Development setup

```bash
make db-up
make migrate-up
make run
```

Run the checks before opening a pull request:

```bash
make check
```

## Pull requests

Pull requests should:

- explain the problem and the proposed solution;
- include tests for behavior changes;
- keep unrelated changes out of the same pull request;
- update documentation when user-facing behavior changes;
- pass the CI checks.

## License

By contributing to Aresta, you agree that your contributions will be licensed under the GNU Affero General Public License v3.0.
