# Contributing

We welcome contributions! Please follow this workflow.

## Development Workflow

1. Fork the repository
2. Create a feature branch: `git checkout -b feature/my-feature`
3. Make changes and test locally
4. Run linting and tests before committing

## Before Submitting a PR

Run the following commands:

```bash
make fmt
make vet
make lint
make test
```

All checks must pass before opening a pull request.

## Pull Request Process

1. Ensure code passes all checks (`make fmt`, `make vet`, `make lint`, `make test`)
2. Update documentation if needed
3. Add tests for new functionality
4. Write clear commit messages
5. Link related issues in PR description

## Code Style

- Follow Go conventions and idioms
- Use `make fmt` for formatting
- Run `make vet` to catch common errors
- Adhere to linter rules from `make lint`

## Testing

- Write unit tests for new features
- Run `make test` to execute all tests
- Maintain or improve code coverage

## Questions?

Open an issue or start a discussion in the repository.
