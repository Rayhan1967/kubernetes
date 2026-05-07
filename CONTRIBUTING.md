# Contributing to DevOps Presentation

Thank you for your interest in contributing!

## Development Setup

1. Clone the repository
2. Install dependencies:
   - Go 1.21+
   - Docker & Docker Compose
   - Kind (Kubernetes in Docker)
   - kubectl
   - Terraform 1.0+
   - Helm 3+

3. Run the application locally:
   ```bash
   cd app
   docker-compose up -d
   ```

## Making Changes

1. Create a feature branch: `git checkout -b feature/your-feature-name`
2. Make your changes
3. Run tests: `cd app && go test -v ./...`
4. Ensure linting passes: `golangci-lint run`
5. Commit your changes with clear commit messages
6. Push to your fork and submit a pull request

## Commit Message Format

Use conventional commits:
- `feat: add new feature`
- `fix: resolve bug`
- `docs: update documentation`
- `test: add tests`
- `chore: maintenance tasks`

## Testing

All new features must include tests:
```bash
cd app
go test -v -race ./...
```

## Code Style

- Follow Go conventions
- Run linter: `golangci-lint run`
- Ensure `go mod tidy` is run before committing

## Pull Request Process

1. Update documentation for any changed functionality
2. Add tests for new features
3. Ensure CI passes
4. Request review from maintainers
5. Squash commits if needed before merging

## Questions?

Open an issue for discussion before starting major changes.