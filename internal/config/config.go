// Package config загружает и объединяет конфигурацию из нескольких источников.
//
// Приоритет источников (от высшего к низшему):
//  1. Флаги (--base, --cover, --threshold, --md, --json)
//  2. Env-переменные (DIFF_COVER_*)
//  3. YAML-конфиг (--config flag)
//  4. Defaults (жестко заданные значения)
//
// Функция Init — единственная точка входа для инициализации конфигурации.
// Она регистрирует флаги, парсит их, загружает YAML/env, валидирует.
//
// Оставшиеся поля:
//   - Base              — базовая ветка/SHA для diff (diff/parser.go)
//   - CoverProfile      — путь к coverprofile-файлу (cover/parser.go)
//   - Threshold         — общий порог покрытия (gate.go)
//   - PackageThresholds — индивидуальные пороги по пакетам (gate.go)
//   - ModulePath        — module path из go.mod (cover/parser.go)
//   - ExcludeFiles      — glob-паттерны для исключения файлов (matcher)
//   - ExcludePackages   — Go-имена пакетов для исключения (matcher)
package config

import (
	"bufio"
	"diff-coverage-gate/pkg/result"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config содержит все параметры настройки программы.
type Config struct {
	// Base — базовая ветка/SHA для сравнения (origin/main, master, SHA).
	// Используется в: internal/diff/parser.go
	Base string

	// CoverProfile — путь к coverprofile-файлу (cover.out).
	CoverProfile string

	// Threshold — общий порог покрытия в процентах (0-100).
	Threshold float64

	// PackageThresholds — мапа порогов покрытия по пакетам:
	// ключ — имя пакета (например, "internal/handler"), значение — порог в % (0-100).
	// Если пакет указан здесь, для него используется индивидуальный порог вместо общего Threshold.
	PackageThresholds map[string]int

	// ModulePath — module path из go.mod (для нормализации путей в coverprofile).
	ModulePath string

	// ExcludeFiles — glob-паттерны для исключения файлов (например, *_test.go).
	// Используется стандартный filepath.Match: '**' не поддерживается,
	// используйте '*', '?' и '[...]' (матчинг по одному сегменту пути).
	ExcludeFiles []string

	// ExcludePackages — полные Go-имена пакетов для исключения (например, internal/mocks).
	ExcludePackages []string

	// GenerateMarkdownSummary — формировать ли markdown summary для GitHub.
	GenerateMarkdownSummary bool

	// GenerateJSONReport — формировать ли JSON report.
	GenerateJSONReport bool

	ComplRegex map[string]*regexp.Regexp
}

// ==================== Defaults ====================

// DefaultConfig возвращает конфигурацию со значениями по умолчанию.
func DefaultConfig() Config {
	return Config{
		Base:                    "origin/main",
		Threshold:               80.0,
		CoverProfile:            "cover.out",
		ExcludeFiles:            []string{},
		ExcludePackages:         []string{},
		GenerateMarkdownSummary: false,
		GenerateJSONReport:      false,
	}
}

// ==================== YAML Loading ====================

// yamlConfig — внутренняя структура для парсинга YAML.
// Указатели используются, чтобы отличить "поле не задано" от "поле задано нулём/false".
type yamlConfig struct {
	Base                    string         `yaml:"base"`
	Cover                   string         `yaml:"cover"`
	Threshold               *float64       `yaml:"threshold"`
	PackageThresholds       map[string]int `yaml:"package_thresholds"`
	Exclude                 yamlExclude    `yaml:"exclude"`
	GenerateMarkdownSummary *bool          `yaml:"generate_markdown_summary"`
	GenerateJSONReport      *bool          `yaml:"generate_json_report"`
}

// yamlExclude — структура для секции exclude в YAML.
type yamlExclude struct {
	Files    []string `yaml:"files"`
	Packages []string `yaml:"packages"`
}

// applyYAML читает YAML-файл и применяет его значения к cfg.
//
// Если path == "" — ничего не делает.
// Если файл не существует:
//   - mustExist == false → тихо игнорируется (конфиг по умолчанию)
//   - mustExist == true  → возвращается ошибка (пользователь явно передал --config)
//
// Применяются только поля, которые были явно заданы в YAML
// (для bool-полей используется указатель, для threshold — тоже).
func applyYAML(cfg *Config, path string, mustExist bool) error {
	if path == "" {
		return nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			if mustExist {
				return fmt.Errorf("yaml config %q not found", path)
			}
			return nil
		}
		return fmt.Errorf("read yaml config: %w", err)
	}

	var yc yamlConfig
	if err := yaml.Unmarshal(data, &yc); err != nil {
		return fmt.Errorf("parse yaml config: %w", err)
	}

	if yc.Base != "" {
		cfg.Base = yc.Base
	}
	if yc.Cover != "" {
		cfg.CoverProfile = yc.Cover
	}
	if yc.Threshold != nil {
		cfg.Threshold = *yc.Threshold
	}
	if len(yc.Exclude.Files) > 0 {
		cfg.ExcludeFiles = yc.Exclude.Files
	}
	if len(yc.Exclude.Packages) > 0 {
		cfg.ExcludePackages = yc.Exclude.Packages
	}
	if len(yc.PackageThresholds) > 0 {
		cfg.PackageThresholds = yc.PackageThresholds
	}
	if yc.GenerateMarkdownSummary != nil {
		cfg.GenerateMarkdownSummary = *yc.GenerateMarkdownSummary
	}
	if yc.GenerateJSONReport != nil {
		cfg.GenerateJSONReport = *yc.GenerateJSONReport
	}

	return nil
}

// LoadYAML загружает конфигурацию из YAML-файла поверх DefaultConfig.
// Возвращает Config с полями из YAML; незаданные поля берутся из DefaultConfig.
// Если файл не существует — возвращает DefaultConfig без ошибки.
//
// Примечание: Init не использует LoadYAML — он применяет YAML через applyYAML
// напрямую к конфигу, чтобы не «замораживать» дефолтные значения.
func LoadYAML(path string) (Config, error) {
	cfg := DefaultConfig()
	if err := applyYAML(&cfg, path, false); err != nil {
		return cfg, err
	}
	return cfg, nil
}

// ==================== Init ====================

// Init — единая точка входа для инициализации конфигурации.
//
// Порядок применения источников (от низшего к высшему приоритету):
//
//  1. DefaultConfig()
//  2. YAML (--config)
//  3. Env (DIFF_COVER_*)
//  4. Флаги (--base, --cover, --threshold, --md, --json)
//
// Флаги: применяются только если пользователь передал их явно
// (определяется через flag.Visit).
//
// Env-переменные (ошибки парсинга возвращаются, а не игнорируются):
//
//	DIFF_COVER_BASE
//	DIFF_COVER_COVER
//	DIFF_COVER_THRESHOLD
//	DIFF_COVER_GENERATE_MARKDOWN_SUMMARY
//	DIFF_COVER_GENERATE_JSON_REPORT
func Init() (Config, error) {
	// 1. Значения по умолчанию — используем как defaults и для регистрации флагов.
	def := DefaultConfig()

	// 2. Регистрация флагов
	baseFlag := flag.String("base", def.Base, "base branch for diff comparison")
	coverFlag := flag.String("cover", def.CoverProfile, "coverage profile file")
	thresholdFlag := flag.Float64("threshold", def.Threshold, "minimum coverage threshold (0-100)")
	configFlag := flag.String("config", "", "path to YAML config file")
	mdFlag := flag.Bool("md", def.GenerateMarkdownSummary, "enable markdown summary for GitHub")
	jsonFlag := flag.Bool("json", def.GenerateJSONReport, "enable JSON report")

	// 3. Парсинг флагов
	flag.Parse()

	// 4. Запоминаем, какие флаги пользователь передал явно
	visited := make(map[string]bool)
	flag.Visit(func(f *flag.Flag) {
		visited[f.Name] = true
	})

	// 5. Defaults
	cfg := DefaultConfig()

	// 6. YAML (переопределяет defaults)
	// Если --config передан явно, а файла нет — вернём ошибку.
	if err := applyYAML(&cfg, *configFlag, visited["config"]); err != nil {
		return Config{}, fmt.Errorf("load yaml: %w", err)
	}

	// 7. Env (переопределяет YAML); ошибки парсинга возвращаются.
	if err := cfg.ApplyEnv(); err != nil {
		return Config{}, fmt.Errorf("apply env: %w", err)
	}

	// 8. Флаги (переопределяют env, YAML и defaults — но только явно заданные)
	if visited["base"] {
		cfg.Base = *baseFlag
	}
	if visited["cover"] {
		cfg.CoverProfile = *coverFlag
	}
	if visited["threshold"] {
		cfg.Threshold = *thresholdFlag
	}
	if visited["md"] {
		cfg.GenerateMarkdownSummary = *mdFlag
	}
	if visited["json"] {
		cfg.GenerateJSONReport = *jsonFlag
	}

	// 9. Автоопределение ModulePath
	cfg.ModulePath = detectModulePath()

	// 10. Валидация
	if err := cfg.Validate(); err != nil {
		return Config{}, fmt.Errorf("validate config: %w", err)
	}

	cfg.ComplRegex = map[string]*regexp.Regexp{}

	for _, val := range cfg.ExcludeFiles {
		reg, err := regexp.Compile(result.ConvertPattern(val))
		if err != nil {
			fmt.Printf("fail compiler regex, err%v\n", err)
			return Config{}, err
		}
		cfg.ComplRegex[val] = reg
	}

	return cfg, nil
}

// ==================== Env ====================

// ApplyEnv применяет env-переменные к Config.
// Префикс: DIFF_COVER_
//
// Возвращает ошибку, если значение переменной не удалось распарсить.
//
// Примеры:
//
//	DIFF_COVER_BASE=main
//	DIFF_COVER_THRESHOLD=90
//	DIFF_COVER_COVER=cover.out
//	DIFF_COVER_GENERATE_MARKDOWN_SUMMARY=true
//	DIFF_COVER_GENERATE_JSON_REPORT=1
func (c *Config) ApplyEnv() error {
	if v := os.Getenv("DIFF_COVER_BASE"); v != "" {
		c.Base = v
	}

	if v := os.Getenv("DIFF_COVER_COVER"); v != "" {
		c.CoverProfile = v
	}

	if v := os.Getenv("DIFF_COVER_THRESHOLD"); v != "" {
		val, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return fmt.Errorf("invalid DIFF_COVER_THRESHOLD %q: %w", v, err)
		}
		c.Threshold = val
	}

	if v := os.Getenv("DIFF_COVER_GENERATE_MARKDOWN_SUMMARY"); v != "" {
		val, err := strconv.ParseBool(v)
		if err != nil {
			return fmt.Errorf("invalid DIFF_COVER_GENERATE_MARKDOWN_SUMMARY %q: %w", v, err)
		}
		c.GenerateMarkdownSummary = val
	}

	if v := os.Getenv("DIFF_COVER_GENERATE_JSON_REPORT"); v != "" {
		val, err := strconv.ParseBool(v)
		if err != nil {
			return fmt.Errorf("invalid DIFF_COVER_GENERATE_JSON_REPORT %q: %w", v, err)
		}
		c.GenerateJSONReport = val
	}

	return nil
}

// ==================== Validation ====================

// Validate проверяет корректность конфигурации.
// Возвращает error, если:
//   - Base пустой
//   - Threshold вне диапазона [0, 100]
//   - PackageThresholds содержит значение вне диапазона [0, 100]
//   - CoverProfile пустой или недоступен (нет файла / permission denied / и т.п.)
//   - ExcludeFiles содержит пустой или некорректный glob-паттерн
func (c *Config) Validate() error {
	if c.Base == "" {
		return fmt.Errorf("base branch is empty")
	}

	if c.Threshold < 0 || c.Threshold > 100 {
		return fmt.Errorf("threshold %.1f вне диапазона [0, 100]", c.Threshold)
	}

	for pkg, th := range c.PackageThresholds {
		if th < 0 || th > 100 {
			return fmt.Errorf("порог для пакета %q (%d) вне диапазона [0, 100]", pkg, th)
		}
	}

	if c.CoverProfile == "" {
		return fmt.Errorf("coverProfile пустой — укажите coverprofile")
	}

	if _, err := os.Stat(c.CoverProfile); err != nil {
		return fmt.Errorf("проблема с coverprofile %q: %w", c.CoverProfile, err)
	}

	for _, pattern := range c.ExcludeFiles {
		if pattern == "" {
			return fmt.Errorf("excludeFiles содержит пустой паттерн")
		}
		if _, err := filepath.Match(pattern, "_"); err != nil {
			return fmt.Errorf("некорректный glob-паттерн в excludeFiles: %q: %w", pattern, err)
		}
	}

	return nil
}

// ==================== Module Detection ====================

// detectModulePath пытается прочитать module path из go.mod.
// Возвращает пустую строку, если go.mod не найден или некорректен.
func detectModulePath() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}

	for {
		path := filepath.Join(dir, "go.mod")
		data, err := os.ReadFile(path)
		if err == nil {
			return parseModulePath(data)
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}

	return ""
}

// parseModulePath извлекает module path из содержимого go.mod.
// Отрезает однострочный комментарий '// ...' в конце строки module.
func parseModulePath(data []byte) string {
	scanner := bufio.NewScanner(strings.NewReader(string(data)))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "module ") {
			path := strings.TrimSpace(strings.TrimPrefix(line, "module "))
			if before, _, found := strings.Cut(path, "//"); found {
				path = strings.TrimSpace(before)
			}
			return path
		}
	}
	return ""
}
