# Contributing to PORTACE

First off, thank you for considering contributing to PORTACE! It's people like you who make it a better tool for everyone.

## 🚀 Development Workflow

1. **Fork** the repository and create your branch from `main`.
2. **Install dependencies** using `go mod tidy`.
3. **Make your changes**. If you're adding a feature, please include relevant tests.
4. **Run Linting**: We use standard Go formatting. Run `go fmt ./...`.
5. **Test locally**: Ensure `go build` works and the tray icon appears and functions correctly.
6. **Issue Pull Request**: Describe your changes in detail.

## 🌿 Branch Naming Convention

- `feat/feature-name` for new features.
- `fix/bug-name` for bug fixes.
- `docs/description` for documentation only.
- `refactor/component` for code refactoring.

## 📏 Linting & Formatting

- All Go code must be formatted with `gofmt`.
- Comments should follow standard Go conventions (starting with the function/type name).
- Aim for a clean, modular architecture.

## 🤝 Pull Request Rules

- **Link the issue**: Every PR should ideally link to an existing issue.
- **One PR, one concern**: Don't bundle multiple unrelated changes into a single PR.
- **Tested**: Ensure your changes don't break existing functionality.

Questions? Feel free to open an issue or reach out to @bangaping27.
