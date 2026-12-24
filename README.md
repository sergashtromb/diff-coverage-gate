# diff-coverage-gate

**diff-coverage-gate** is a utility for checking diff coverage in Go projects. It compares coverage profile data (`cover.out`) with changed lines in the current git diff and verifies that the coverage of new/modified lines meets a specified threshold.

The utility is designed for use in CI/CD pipelines (GitHub Actions, GitLab CI, etc.) to prevent code quality degradation.

## Documentation

- [Full documentation](./docs/en.md) — detailed guide: installation, usage, configuration, output, architecture
- [Полная документация (RU)](./docs/ru.md) — подробное описание: установка, использование, конфигурация, вывод, архитектура

## Quick Start

```bash
# Build
go build -o diff-coverage-gate .

# Run with defaults (cover.out, origin/main, 80%)
./diff-coverage-gate

# Custom threshold
./diff-coverage-gate --threshold 90

# With reports enabled
./diff-coverage-gate --threshold 85 --md --json
```

## Exit Codes

| Code | Meaning |
|------|---------|
| `0` | Coverage threshold met — PASS, or no changed lines in diff |
| `1` | Coverage threshold NOT met — FAIL, or an error occurred |

## Requirements

- Go 1.27+
- Git (for diff extraction)
- A generated `cover.out` file (via `go test -coverprofile=cover.out`)

## Exit Codes

| Code | Meaning |
|------|---------|
| `0` | Coverage threshold met — PASS, or no changed lines in diff |
| `1` | Coverage threshold NOT met — FAIL, or an error occurred |

## Issues

If you find a bug or have a suggestion, please [open an issue](https://github.com/sergashtromb/diff-coverage-gate/issues).

## License

[GNU AGPL v3](./LICENSE)
