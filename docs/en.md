# diff-coverage-gate — Full Documentation

**diff-coverage-gate** is a utility for checking diff coverage in Go projects. It compares coverage profile data (`cover.out`) with changed lines in the current git diff and verifies that the coverage of new/modified lines meets a specified threshold.

The utility is designed for use in CI/CD pipelines (GitHub Actions, GitLab CI, etc.) to prevent code quality degradation.

---

## Installation

### Build from source

```bash
go build -o diff-coverage-gate .
```

### Using Go install

```bash
go install github.com/sergashtromb/diff-coverage-gate@latest
```

---

## Usage

### Command-line flags

| Flag | Default | Description |
|------|---------|-------------|
| `--base` | `origin/main` | Base branch/SHA for diff comparison |
| `--cover` | `cover.out` | Path to the coverage profile file |
| `--threshold` | `80` | Minimum coverage threshold (0-100) |
| `--config` | (empty) | Path to YAML config file |
| `--md` | `false` | Enable markdown summary for GitHub |
| `--json` | `false` | Enable JSON report |

### Examples

#### Basic usage

```bash
# Run with defaults (cover.out, origin/main, 80% threshold)
./diff-coverage-gate

# Custom threshold
./diff-coverage-gate --threshold 90

# Custom cover profile and base branch
./diff-coverage-gate --cover my-cover.out --base main
```

#### With YAML config

Create a config file (`config.yaml`):

```yaml
# Base branch or commit SHA for diff comparison
base: origin/master

# Path to the coverage profile file
cover: cover.out

# Minimum coverage threshold (0-100)
threshold: 85

# Enable markdown summary for GitHub (default: false)
generate_markdown_summary: true

# Enable JSON report (default: false)
generate_json_report: true

# Per-package coverage thresholds (package -> threshold %)
package_thresholds:
  internal/handler: 90
  internal/service: 85
  pkg/api: 95

# Exclude patterns
exclude:
  # Glob patterns for file exclusion
  files:
    - "**/*_test.go"
    - "**/mocks/*.go"

  # Full Go package names to exclude
  packages:
    - "internal/mocks"
    - "internal/testutils"
```

Run with config:

```bash
./diff-coverage-gate --config config.yaml
```

#### Enable reports

By default both reports are disabled. Use `--md` and/or `--json` flags to enable:

```bash
# Enable both reports
./diff-coverage-gate --md --json

# Enable only markdown summary
./diff-coverage-gate --md

# Enable only JSON report
./diff-coverage-gate --json
```

#### With environment variables

Environment variables have lower priority than command-line flags but higher than YAML config.

| Variable | Description |
|----------|-------------|
| `DIFF_COVER_BASE` | Base branch for diff |
| `DIFF_COVER_COVER` | Cover profile file |
| `DIFF_COVER_THRESHOLD` | Coverage threshold (0-100) |
| `DIFF_COVER_GENERATE_MARKDOWN_SUMMARY` | Enable markdown summary (`true`/`false`) |
| `DIFF_COVER_GENERATE_JSON_REPORT` | Enable JSON report (`true`/`false`) |

```bash
export DIFF_COVER_BASE=main
export DIFF_COVER_THRESHOLD=90
./diff-coverage-gate
```

#### GitHub Actions

```yaml
name: Diff Coverage Gate

on: [pull_request]

jobs:
  coverage:
    runs-on: ubuntu-latest
    steps:
      - name: Checkout
        uses: actions/checkout@v4
        with:
          fetch-depth: 0

      - name: Set up Go
        uses: actions/setup-go@v5
        with:
          go-version: '1.27'

      - name: Generate coverage
        run: go test ./... -coverprofile=cover.out -covermode=atomic

      - name: Run diff-coverage-gate
        uses: ./
        with:
          version: v4
          base: ${{ github.base_ref != '' && format('origin/{0}', github.base_ref) || 'origin/main' }}
          generate-markdown: 'true'
          generate-json: 'true'
```

#### GitHub Action inputs

When using the GitHub Action (`uses: ./`), the following inputs are available:

| Input | Required | Default | Description |
|-------|----------|---------|-------------|
| `version` | yes | — | Version to download (e.g. `v4`, `latest`) |
| `config-file` | no | `''` | Path to YAML config file (e.g. `.github/diff-cover-cf.yaml`) |
| `base` | no | `''` | Base branch/commit for diff (overrides config `base`) |
| `coverage-file` | no | `''` | Path to coverage profile (overrides config `cover`) |
| `threshold` | no | `''` | Minimum coverage threshold (overrides config `threshold`) |
| `generate-markdown` | no | `false` | Enable markdown summary for GitHub |
| `generate-json` | no | `false` | Enable JSON report |

#### Using with config file

```yaml
name: Diff Coverage Gate

on: [pull_request]

jobs:
  coverage:
    runs-on: ubuntu-latest
    steps:
      - name: Checkout
        uses: actions/checkout@v4
        with:
          fetch-depth: 0

      - name: Set up Go
        uses: actions/setup-go@v5
        with:
          go-version: '1.27'

      - name: Generate coverage
        run: go test ./... -coverprofile=cover.out -covermode=atomic

      - name: Run diff-coverage-gate
        uses: ./
        with:
          version: v4
          config-file: .github/diff-cover-cf.yaml
          base: ${{ github.base_ref != '' && format('origin/{0}', github.base_ref) || 'origin/main' }}
          generate-markdown: 'true'
          generate-json: 'true'
```

---

## Configuration

### Priority order

Configuration values are loaded in the following order (higher priority overrides lower):

1. **Defaults** — hardcoded default values
2. **YAML config** — values from `--config` file
3. **Environment variables** — `DIFF_COVER_*`
4. **Command-line flags** — `--base`, `--cover`, `--threshold`, `--md`, `--json`

```
flags > env vars > YAML config > defaults
```

> **Important:** Flags are only applied if the user passed them explicitly (via `flag.Visit`). This prevents overwriting values from env/YAML when the user doesn't specify anything on the command line.

### YAML config format

```yaml
# Base branch or commit SHA for diff comparison
base: origin/main

# Path to the coverage profile file
cover: cover.out

# Minimum coverage threshold (0-100)
threshold: 80

# Enable markdown summary for GitHub (default: false)
generate_markdown_summary: true

# Enable JSON report (default: false)
generate_json_report: true

# Per-package coverage thresholds (package -> threshold %)
package_thresholds:
  internal/handler: 90
  internal/service: 85
  pkg/api: 95

# Exclude patterns
exclude:
  # Glob patterns for file exclusion
  files:
    - "**/*_test.go"
    - "**/mocks/*.go"

  # Full Go package names to exclude
  packages:
    - "internal/mocks"
    - "internal/testutils"
```

#### package_thresholds — per-package thresholds

The `package_thresholds` field allows setting different coverage thresholds for specific packages. If a package is listed here, its individual threshold is used instead of the global `threshold`.

| Key | Type | Description |
|-----|------|-------------|
| `package_thresholds.<package>` | `int` | Coverage threshold (%) for the specified package |

---

## How It Works

1. **Parses the coverage profile** — reads the Go coverage profile file (typically `cover.out` generated by `go test -coverprofile=cover.out`).
2. **Gets the git diff** — retrieves the diff between the current branch and the base branch (e.g., `origin/main`) using `git diff --diff-filter=AM -U0 <base>...HEAD`.
3. **Matches lines** — correlates changed lines from the diff with their coverage status (covered, uncovered, or not instrumented).
4. **Checks the threshold** — calculates the coverage percentage and compares it against the configured threshold (global and/or per-package).
5. **Generates reports** — outputs results in text (stdout), Markdown (GitHub Summary), and JSON formats.

### Exit Codes

| Code | Meaning |
|------|---------|
| `0`  | Coverage threshold met — PASS, or no changed lines in diff |
| `1`  | Coverage threshold NOT met — FAIL, or an error occurred (missing cover.out, git diff error, etc.) |

### Empty diff behavior

If the git diff contains no added or changed lines, the tool prints `No added and change lines` to stdout and exits with code `0`. When `--md` is enabled, an empty markdown summary is written to `$GITHUB_STEP_SUMMARY`.

---

## Output

### Text report (stdout)

```
Diff coverage: 85% (170/200 changed executable lines)
Threshold: 80% - PASS ✅

Packages:
  internal/service: 90% (90/100) ✅
  internal/handler: 75% (75/100) ❌
  pkg/utils: 100% (5/5) ✅

Uncovered lines:
  internal/handler/request.go:42
  internal/handler/response.go:15
```

### JSON report

Written to `diff_coverage_gate_<unix_epoch>.json` (e.g. `diff_coverage_gate_1703400000.json`) in the current working directory when `--json` flag is set or `generate_json_report: true` in YAML.

```json
{
  "overall": {
    "covered": 170,
    "uncovered": 30,
    "not_instrumented": 0,
    "change_ex": 200,
    "cover_percent": 85
  },
  "threshold": 80,
  "packages": {
    "internal/service": {
      "covered": 90,
      "uncovered": 10,
      "not_instrumented": 0,
      "change_ex": 100,
      "cover_percent": 90,
      "passed": true
    },
    "internal/handler": {
      "covered": 75,
      "uncovered": 25,
      "not_instrumented": 0,
      "change_ex": 100,
      "cover_percent": 75,
      "passed": false
    }
  },
  "passed": true
}
```

### Markdown report

Written to `$GITHUB_STEP_SUMMARY` when `--md` flag is set or `generate_markdown_summary: true` in YAML, AND the `GITHUB_STEP_SUMMARY` environment variable is set (GitHub Actions integration).

---

## Architecture

```
main.go
 ├── config.Init()          — load configuration (defaults → YAML → env → flags)
 ├── cover.Parse()          — parse cover.out profile
 ├── diff.GetDiff() + Parse — get and parse git diff
 ├── matcher.Match()        — correlate diff lines with coverage status
 ├── gate.CheckByPercent()  — check if coverage meets threshold
 └── report.Make*Report()   — generate text/JSON/Markdown reports
```

| Package | Purpose |
|---------|---------|
| `internal/config` | Configuration loading and merging (defaults → YAML → env → flags) |
| `internal/cover` | Parsing Go coverage profiles (`cover.out`) |
| `internal/diff` | Getting and parsing `git diff` output |
| `internal/matcher` | Matching diff lines with coverage status |
| `internal/gate` | Threshold checking logic (global + per-package) |
| `internal/report` | Report generation (text, JSON, Markdown) |
| `pkg/result` | Core data types and utilities |

### Dependency diagram

```
main.go
  ├── config.Init()
  ├── cover.CoverParser.Parse()
  ├── diff.DiffParser.GetDiff() + Parse()
  ├── matcher.Match()
  ├── gate.CheckByPercent()
  └── report.MakeTextReport() / MakeJSONReport() / MakeMDReport()

Internal dependencies:
  cover → pkg/result
  diff → pkg/result
  matcher → pkg/result
  gate → pkg/result
  report → pkg/result

pkg/result depends on nothing (root package).
```

**Rule:** dependencies always point **inward**. `pkg/result` is the only package in `pkg/`, and it depends on nothing.

---

## Requirements

- Go 1.21+
- Git (for diff extraction)
- A generated `cover.out` file (via `go test -coverprofile=cover.out`)

---

## License

[GNU AGPL v3](./LICENSE)
