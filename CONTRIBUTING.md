# Contributing to go2markdown

Thank you for your interest in contributing to go2markdown. This document provides guidelines and instructions for contributing to this open-source Go library.

---

## Code of Conduct

By participating in this project, you agree to maintain a respectful and inclusive environment for all contributors.

---

## How to Contribute

### Reporting Bugs

Before reporting a bug, please:

1. Check if the issue already exists in the [issue tracker](https://github.com/EdAmplified/go2markdown/issues)
2. Try to reproduce the issue with the latest version
3. Gather relevant information (Go version, OS, error messages, etc.)

When creating a bug report, please include:

- Clear description of the issue
- Steps to reproduce
- Expected vs. actual behavior
- Environment details (Go version, OS, etc.)
- Minimal code example that demonstrates the issue (if applicable)

### Suggesting Features

Feature suggestions are welcome. Please:

1. Check existing issues and discussions first
2. Open a [discussion](https://github.com/EdAmplified/go2markdown/discussions) or [issue](https://github.com/EdAmplified/go2markdown/issues/new)
3. Describe the use case and benefits
4. Provide examples if possible

### Contributing Code

#### Prerequisites

- Go 1.25 or later
- Familiarity with Go best practices
- Understanding of the library's purpose and API

#### Development Setup

1. Fork the repository
2. Clone your fork:
   ```bash
   git clone https://github.com/EdAmplified/go2markdown.git
   cd go2markdown
   ```
3. Create a branch for your changes:
   ```bash
   git checkout -b feat/your-feature-name
   # or
   git checkout -b fix/your-bug-fix
   ```

#### Code Style

- Follow [Effective Go](https://go.dev/doc/effective_go) guidelines
- Use `gofmt` for formatting (automatically enforced)
- Use `goimports` for import organization (automatically enforced)
- Follow the existing code style and patterns
- Write clear, self-documenting code
- Add comments for exported functions and types

#### Testing

- Write tests for new features and bug fixes
- Ensure all tests pass: `go test ./...`
- Run tests with race detection: `go test -race ./...`
- Maintain or improve test coverage
- Include example tests when adding new functionality

#### Commit Messages

We follow [Conventional Commits](https://www.conventionalcommits.org/) format:

```
<type>(<scope>): <description>

[optional body]

[optional footer]
```

**Types:**
- `feat`: New feature
- `fix`: Bug fix
- `docs`: Documentation changes
- `test`: Test additions or changes
- `refactor`: Code refactoring
- `chore`: Maintenance tasks
- `perf`: Performance improvements

**Examples:**
```
feat(docx): add table conversion support
fix(pdf): resolve image extraction issue
docs: update README with usage examples
test(parser): add unit tests for edge cases
```

#### Pre-commit Hooks

We use [lefthook](https://github.com/evilmartians/lefthook) for pre-commit checks:

```bash
# Install lefthook (if not already installed)
go install github.com/evilmartians/lefthook@latest

# Install hooks
lefthook install
```

Hooks will automatically:
- Check code formatting (gofmt)
- Check import organization (goimports)
- Detect secrets (gitleaks)
- Validate commit messages

#### Pull Request Process

1. **Update your branch:**
   ```bash
   git fetch origin
   git rebase origin/main
   ```

2. **Ensure all checks pass:**
   - All tests pass
   - Code is formatted (`gofmt -w .`)
   - Imports are organized (`goimports -w .`)
   - Linter passes (`golangci-lint run`)
   - No secrets detected

3. **Create a Pull Request:**
   - Use a clear, descriptive title
   - Reference related issues
   - Describe what changes you made and why
   - Include examples or test cases
   - Update documentation if needed

4. **Respond to feedback:**
   - Address review comments
   - Make requested changes
   - Keep the PR focused and manageable

#### PR Checklist

Before submitting, ensure:

- [ ] Code follows Go conventions and project style
- [ ] All tests pass (`go test ./...`)
- [ ] Tests include new functionality
- [ ] Code is formatted (`gofmt`)
- [ ] Imports are organized (`goimports`)
- [ ] Linter passes (`golangci-lint run`)
- [ ] Documentation is updated (if needed)
- [ ] Commit messages follow Conventional Commits
- [ ] No secrets or sensitive data are included

---

## Development Guidelines

### Project Structure

```
go2markdown/
├── cmd/              # CLI tools (if any)
├── internal/         # Internal packages
│   ├── docx/        # DOCX conversion logic
│   ├── pdf/         # PDF conversion logic
│   └── markdown/    # Markdown generation
├── testdata/        # Test files
└── *.go            # Main package files
```

### Adding New Features

1. **Plan your approach:**
   - Understand the existing architecture
   - Consider backward compatibility
   - Think about edge cases

2. **Write tests first (TDD):**
   - Define expected behavior
   - Write failing tests
   - Implement feature
   - Ensure tests pass

3. **Keep it simple:**
   - Prefer simple solutions
   - Avoid over-engineering
   - Follow Go idioms

4. **Document your code:**
   - Add godoc comments for exported symbols
   - Include usage examples
   - Update README if needed

### Error Handling

- Use Go's standard error handling patterns
- Return descriptive error messages
- Wrap errors with context when appropriate
- Use `errors.Is` and `errors.As` for error checking

### Dependencies

- Prefer standard library when possible
- Use well-maintained dependencies with permissive licenses (MIT, Apache 2.0)
- Keep dependencies minimal
- Document why external dependencies are needed

---

## Code Review

All contributions require review before merging. Reviewers will check:

- Code quality and style
- Test coverage
- Documentation completeness
- Backward compatibility
- Performance implications

Be patient and open to feedback. Reviews are collaborative, not adversarial.

---

## Recognition

Contributors will be:

- Credited in release notes
- Listed in the project's contributors
- Acknowledged in relevant documentation

---

## Questions?

- Open a [discussion](https://github.com/EdAmplified/go2markdown/discussions)
- Check existing [issues](https://github.com/EdAmplified/go2markdown/issues)
- Review the [documentation](https://pkg.go.dev/github.com/edamplified/go2markdown)

---

## License

By contributing, you agree that your contributions will be licensed under the [MIT License](LICENSE.md).

---

Thank you for contributing to go2markdown.
