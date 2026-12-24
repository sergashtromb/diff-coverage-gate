# diff-coverage-gate — Полная документация

**diff-coverage-gate** — утилита для проверки покрытия изменённого кода (diff coverage gate) в Go-проектах. Она сравнивает данные профиля покрытия (`cover.out`) с изменёнными строками в текущем git diff и проверяет, что покрытие новых/изменённых строк соответствует заданному порогу.

Утилита предназначена для использования в CI/CD пайплайнах (GitHub Actions, GitLab CI и т.д.) для предотвращения падения качества кода.

---

## Установка

### Сборка из исходного кода

```bash
go build -o diff-coverage-gate.exe .
```

### Установка через Go

```bash
go install github.com/sergashtromb/diff-coverage-gate@latest
```

---

## Использование

### Командные флаги

| Флаг | Значение по умолчанию | Описание |
|------|-----------------------|----------|
| `--base` | `origin/main` | Базовая ветка/SHA для сравнения diff |
| `--cover` | `cover.out` | Путь к файлу профиля покрытия |
| `--threshold` | `80` | Минимальный порог покрытия (0-100) |
| `--config` | (пусто) | Путь к YAML-файлу конфигурации |
| `--md` | `false` | Включить markdown summary для GitHub |
| `--json` | `false` | Включить JSON отчёт |

### Примеры

#### Базовое использование

```bash
# Запуск с настройками по умолчанию (cover.out, origin/main, 80%)
./diff-coverage-gate.exe

# Кастомный порог
./diff-coverage-gate.exe --threshold 90

# Кастомный coverprofile и базовая ветка
./diff-coverage-gate.exe --cover my-cover.out --base main
```

#### С YAML-конфигурацией

Создайте файл конфигурации (`config.yaml`):

```yaml
# Базовая ветка или SHA коммита для сравнения diff
base: origin/master

# Путь к файлу профиля покрытия
cover: cover.out

# Минимальный порог покрытия (0-100)
threshold: 85

# Включить markdown summary для GitHub (по умолчанию: false)
generate_markdown_summary: true

# Включить JSON отчёт (по умолчанию: false)
generate_json_report: true

# Индивидуальные пороги покрытия по пакетам (пакет → порог %)
package_thresholds:
  internal/handler: 90
  internal/service: 85
  pkg/api: 95

# Паттерны исключения
exclude:
  # Glob-паттерны для исключения файлов
  files:
    - "**/*_test.go"
    - "**/mocks/*.go"

  # Полные имена Go-пакетов для исключения
  packages:
    - "internal/mocks"
    - "internal/testutils"
```

Запуск с конфигом:

```bash
./diff-coverage-gate.exe --config config.yaml
```

#### Включение отчётов

По умолчанию оба отчёта отключены. Используйте флаги `--md` и/или `--json`:

```bash
# Включить оба отчёта
./diff-coverage-gate.exe --md --json

# Включить только markdown summary
./diff-coverage-gate.exe --md

# Включить только JSON отчёт
./diff-coverage-gate.exe --json
```

#### С переменными окружения

Переменные окружения имеют приоритет ниже, чем флаги командной строки, но выше, чем YAML-конфиг.

| Переменная | Описание |
|------------|----------|
| `DIFF_COVER_BASE` | Базовая ветка для diff |
| `DIFF_COVER_COVER` | Файл профиля покрытия |
| `DIFF_COVER_THRESHOLD` | Порог покрытия (0-100) |
| `DIFF_COVER_GENERATE_MARKDOWN_SUMMARY` | Включить markdown summary (`true`/`false`) |
| `DIFF_COVER_GENERATE_JSON_REPORT` | Включить JSON отчёт (`true`/`false`) |

```bash
export DIFF_COVER_BASE=main
export DIFF_COVER_THRESHOLD=90
./diff-coverage-gate.exe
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

#### Входы GitHub Action

При использовании GitHub Action (`uses: ./`) доступны следующие входы:

| Вход | Обязательный | По умолчанию | Описание |
|------|--------------|--------------|----------|
| `version` | да | — | Версия для скачивания (например, `v4`, `latest`) |
| `config-file` | нет | `''` | Путь к YAML-файлу конфигурации (например, `.github/diff-cover-cf.yaml`) |
| `base` | нет | `''` | Базовая ветка/коммит для diff (переопределяет `base` из конфига) |
| `coverage-file` | нет | `''` | Путь к файлу покрытия (переопределяет `cover` из конфига) |
| `threshold` | нет | `''` | Минимальный порог покрытия (переопределяет `threshold` из конфига) |
| `generate-markdown` | нет | `false` | Включить markdown summary для GitHub |
| `generate-json` | нет | `false` | Включить JSON отчёт |

#### Использование с YAML-конфигом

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

## Конфигурация

### Порядок приоритетов

Значения конфигурации загружаются в следующем порядке (более высокий приоритет перезаписывает более низкий):

1. **Значения по умолчанию** — жёстко заданные значения в коде
2. **YAML-конфиг** — значения из файла `--config`
3. **Переменные окружения** — `DIFF_COVER_*`
4. **Флаги командной строки** — `--base`, `--cover`, `--threshold`, `--md`, `--json`

```
flags > env vars > YAML config > defaults
```

> **Важно:** Флаги применяются только если пользователь передал их явно (через `flag.Visit`). Это позволяет не перезаписывать значения из env/YAML, если пользователь ничего не указал в командной строке.

### Формат YAML-конфига

```yaml
# Базовая ветка или SHA коммита для сравнения diff
base: origin/main

# Путь к файлу профиля покрытия
cover: cover.out

# Минимальный порог покрытия (0-100)
threshold: 80

# Включить markdown summary для GitHub (по умолчанию: false)
generate_markdown_summary: true

# Включить JSON отчёт (по умолчанию: false)
generate_json_report: true

# Индивидуальные пороги покрытия по пакетам (пакет → порог %)
package_thresholds:
  internal/handler: 90
  internal/service: 85
  pkg/api: 95

# Паттерны исключения
exclude:
  # Glob-паттерны для исключения файлов
  files:
    - "**/*_test.go"
    - "**/mocks/*.go"

  # Полные имена Go-пакетов для исключения
  packages:
    - "internal/mocks"
    - "internal/testutils"
```

#### package_thresholds — индивидуальные пороги по пакетам

Поле `package_thresholds` позволяет устанавливать разные пороги покрытия для конкретных пакетов. Если пакет указан здесь, для него используется индивидуальный порог вместо общего `threshold`.

| Ключ | Тип | Описание |
|------|-----|----------|
| `package_thresholds.<package>` | `int` | Порог покрытия (%) для указанного пакета |

---

## Как это работает

1. **Парсит профиль покрытия** — читает файл профиля покрытия Go (обычно `cover.out`, сгенерированный через `go test -coverprofile=cover.out`).
2. **Получает git diff** — извлекает разницу между текущей веткой и базовой (например, `origin/main`) с помощью `git diff --diff-filter=AM -U0 <base>...HEAD`.
3. **Сопоставляет строки** — соотносит изменённые строки из diff с их статусом покрытия (covered, uncovered, not_instrumented).
4. **Проверяет порог** — вычисляет процент покрытия и сравнивает его с заданным порогом (общим и/или по пакетам).
5. **Генерирует отчёты** — выводит результаты в текстовом формате (stdout), Markdown (GitHub Summary) и JSON.

### Коды выхода

| Код | Значение |
|-----|----------|
| `0` | Порог покрытия достигнут — PASS, либо нет изменённых строк в diff |
| `1` | Порог покрытия НЕ достигнут — FAIL, либо произошла ошибка (отсутствие cover.out, ошибка git diff и т.д.) |

### Поведение при пустом diff

Если git diff не содержит добавленных или изменённых строк, инструмент выводит `No added and change lines` в stdout и завершается с кодом `0`. При включённом `--md` пустой markdown-отчёт записывается в `$GITHUB_STEP_SUMMARY`.

---

## Вывод

### Текстовый отчёт (stdout)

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

### JSON-отчёт

Записывается в файл `diff_coverage_gate_<unix_epoch>.json` (например, `diff_coverage_gate_1703400000.json`) в текущей рабочей директории, когда установлен флаг `--json` или `generate_json_report: true` в YAML.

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

### Markdown-отчёт

Записывается в `$GITHUB_STEP_SUMMARY`, когда установлен флаг `--md` или `generate_markdown_summary: true` в YAML, И установлена переменная окружения `GITHUB_STEP_SUMMARY` (интеграция с GitHub Actions).

---

## Архитектура

```
main.go
 ├── config.Init()          — загрузка конфигурации (defaults → YAML → env → flags)
 ├── cover.Parse()          — парсинг cover.out профиля
 ├── diff.GetDiff() + Parse — получение и парсинг git diff
 ├── matcher.Match()        — сопоставление строк diff со статусом покрытия
 ├── gate.CheckByPercent()  — проверка порога покрытия
 └── report.Make*Report()   — генерация текстовых/JSON/Markdown отчётов
```

| Пакет | Назначение |
|-------|------------|
| `internal/config` | Загрузка и объединение конфигурации (defaults → YAML → env → flags) |
| `internal/cover` | Парсинг профилей покрытия Go (`cover.out`) |
| `internal/diff` | Получение и парсинг вывода `git diff` |
| `internal/matcher` | Сопоставление строк diff со статусом покрытия |
| `internal/gate` | Логика проверки порога (общий + по пакетам) |
| `internal/report` | Генерация отчётов (текст, JSON, Markdown) |
| `pkg/result` | Базовые типы данных и утилиты |

### Диаграмма зависимостей

```
main.go
  ├── config.Init()
  ├── cover.CoverParser.Parse()
  ├── diff.DiffParser.GetDiff() + Parse()
  ├── matcher.Match()
  ├── gate.CheckByPercent()
  └── report.MakeTextReport() / MakeJSONReport() / MakeMDReport()

Внутренние зависимости:
  cover → pkg/result
  diff → pkg/result
  matcher → pkg/result
  gate → pkg/result
  report → pkg/result

pkg/result не зависит ни от кого (корневой пакет).
```

**Правило:** зависимости всегда указывают **внутрь**. `pkg/result` — единственный пакет в `pkg/`, он не зависит ни от кого.

---

## Требования

- Go 1.21+
- Git (для извлечения diff)
- Сгенерированный `cover.out` (`go test -coverprofile=cover.out`)

---

## Лицензия

[GNU AGPL v3](./LICENSE)
