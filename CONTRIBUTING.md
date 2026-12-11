# Contributing to Goravel OpenAPI

Thank you for your interest in contributing to **Goravel OpenAPI**!

## Development Setup

- **Go**: version specified in `go.mod`

### Running Go Tests

```bash
go mod verify
go vet ./...
go test -v -race ./...
```

## Pull Request Guidelines

1. Fork the repository and create a branch from `master`.
2. Use clear, conventional commit messages (`feat: ...`, `fix: ...`, `refactor: ...`, `docs: ...`, `test: ...`) and sign your commits (`git commit -S`).
3. Add or update unit tests for any new or changed behavior.
4. Ensure `go vet ./...` and `go test -race ./...` pass before opening a pull request.
5. Update `README.md` and `docs/index.html` when adding or changing annotations, configuration options, or CLI behavior.

## License

By contributing, you agree that your contributions will be licensed under the [MIT License](LICENSE).
