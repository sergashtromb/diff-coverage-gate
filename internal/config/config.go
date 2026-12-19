// Package config загружает и объединяет конфигурацию из нескольких источников:
// defaults → YAML-файл → флаги → env-переменные.
//
// Приоритет источников (от низшего к высшему):
//  1. Defaults (жестко заданные значения)
//  2. YAML-конфиг (--config flag)
//  3. Флаги (--base, --cover, --threshold)
//  4. Env-переменные (DIFF_COVER_*)
//
// Функция Init — единственная точка входа для инициализации конфигурации.
// Она регистрирует флаги, парсит их, загружает YAML/env, валидирует.
//
// Оставшиеся поля:
//   - Base            — базовая ветка/SHA для diff (diff/parser.go)
//   - CoverProfile    — путь к coverprofile-файлу (cover/parser.go)
//   - Threshold       — общий порог покрытия (gate.go)
//   - ModulePath      — module path из go.mod (cover/parser.go)
//   - ExcludeFiles    — glob-паттерны для исключения файлов (matcher)
//   - ExcludePackages — Go-имена пакетов для исключения (matcher)
package config

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"path/filepath"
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

	// ModulePath — module path из go.mod (для нормализации путей в coverprofile).
	ModulePath string

	// ExcludeFiles — glob-паттерны для исключения файлов (например, **/*_test.go).
	ExcludeFiles []string

	// ExcludePackages — полные Go-имена пакетов для исключения (например, internal/mocks).
	ExcludePackages []string
}

// ==================== Defaults ====================

// DefaultConfig возвращает конфигурацию со значениями по умолчанию.
func DefaultConfig() Config {
	return Config{
		Base:            "origin/main",
		Threshold:       80.0,
		CoverProfile:    "cover.out",
		ExcludeFiles:    []string{},
		ExcludePackages: []string{},
	}
}

// ==================== YAML Loading ====================

// yamlConfig — внутренняя структура для парсинга YAML.
type yamlConfig struct {
	Base      string      `yaml:"base"`
	Cover     string      `yaml:"cover"`
	Threshold *float64    `yaml:"threshold"`
	Exclude   yamlExclude `yaml:"exclude"`
}

// yamlExclude — структура для секции exclude в YAML.
type yamlExclude struct {
	Files    []string `yaml:"files"`
	Packages []string `yaml:"packages"`
}

// LoadYAML загружает конфигурацию из YAML-файла.
// Возвращает Config с полями из YAML. Если файл не существует — возвращает DefaultConfig.
func LoadYAML(path string) (Config, error) {
	cfg := DefaultConfig()

	if path == "" {
		return cfg, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return DefaultConfig(), nil
		}
		return cfg, fmt.Errorf("read yaml config: %w", err)
	}

	var yc yamlConfig
	if err := yaml.Unmarshal(data, &yc); err != nil {
		return cfg, fmt.Errorf("parse yaml config: %w", err)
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

	return cfg, nil
}

// ==================== Init ====================

// Init — единая точка входа для инициализации конфигурации.
// Регистрирует флаги, парсит их, загружает YAML/env, валидирует.
//
// Флаги:
//
//	--base         базовая ветка (по умолчанию origin/main)
//	--cover        coverprofile файл (по умолчанию cover.out)
//	--threshold    порог покрытия (по умолчанию 80)
//	--config       путь к YAML-конфигу (опционально)
//
// Env-переменные:
//
//	DIFF_COVER_BASE
//	DIFF_COVER_COVER
//	DIFF_COVER_THRESHOLD
//
// Приоритет: flags > yaml > defaults, затем env переопределяет всё.
func Init() (Config, error) {
	// 1. Регистрация флагов
	baseFlag := flag.String("base", "origin/main", "base branch for diff comparison")
	coverFlag := flag.String("cover", "cover.out", "coverage profile file")
	thresholdFlag := flag.Float64("threshold", 80.0, "minimum coverage threshold (0-100)")
	configFlag := flag.String("config", "", "path to YAML config file")

	// 2. Парсинг флагов
	flag.Parse()

	// 3. Загрузка defaults
	cfg := DefaultConfig()

	// 4. Применение YAML (если указан)
	yamlCfg, err := LoadYAML(*configFlag)
	if err != nil {
		return Config{}, fmt.Errorf("load yaml: %w", err)
	}
	cfg = Merge(cfg, yamlCfg, Config{})

	// 5. Применение флагов (переопределяют YAML)
	cfg.Base = pickNonEmpty(*baseFlag, cfg.Base)
	if *coverFlag != "" {
		cfg.CoverProfile = *coverFlag
	}
	if *thresholdFlag != 80.0 {
		cfg.Threshold = *thresholdFlag
	}

	// 6. Применение env-переменных (переопределяют флаги)
	cfg.ApplyEnv()

	// 7. Автоопределение ModulePath
	cfg.ModulePath = detectModulePath()

	// 8. Валидация
	if err := cfg.Validate(); err != nil {
		return Config{}, fmt.Errorf("validate config: %w", err)
	}

	return cfg, nil
}

// ==================== Merge ====================

// Merge объединяет несколько Config в один.
// Приоритет: first < second < third (переопределяет поля).
// Для scalar-полей — значение из более приоритетного Config.
// Для slice-полей — конкатенация (без дубликатов).
func Merge(first, second, third Config) Config {
	cfg := first
	cfg.Base = pickNonEmpty(third.Base, second.Base, first.Base)
	cfg.CoverProfile = pickNonEmpty(third.CoverProfile, second.CoverProfile, first.CoverProfile)
	cfg.Threshold = pickNonZero(third.Threshold, second.Threshold, first.Threshold)
	cfg.ModulePath = pickNonEmpty(third.ModulePath, second.ModulePath, first.ModulePath)
	cfg.ExcludeFiles = dedup(concatSlices(first.ExcludeFiles, second.ExcludeFiles, third.ExcludeFiles))
	cfg.ExcludePackages = dedup(concatSlices(first.ExcludePackages, second.ExcludePackages, third.ExcludePackages))
	return cfg
}

// ==================== Env ====================

// ApplyEnv применяет env-переменные к Config.
// Префикс: DIFF_COVER_
// Примеры:
//
//	DIFF_COVER_BASE=main
//	DIFF_COVER_THRESHOLD=90
//	DIFF_COVER_COVER=cover.out
func (c *Config) ApplyEnv() {
	if v := os.Getenv("DIFF_COVER_BASE"); v != "" {
		c.Base = v
	}

	if v := os.Getenv("DIFF_COVER_THRESHOLD"); v != "" {
		if val, err := strconv.ParseFloat(v, 64); err == nil {
			c.Threshold = val
		}
	}

	if v := os.Getenv("DIFF_COVER_COVER"); v != "" {
		c.CoverProfile = v
	}
}

// ==================== Validation ====================

// Validate проверяет корректность конфигурации.
// Возвращает error, если:
//   - Base пустой
//   - Threshold вне диапазона [0, 100]
//   - CoverProfile пустой или файл не существует
func (c *Config) Validate() error {
	if c.Base == "" {
		return fmt.Errorf("base branch is empty")
	}

	if c.Threshold < 0 || c.Threshold > 100 {
		return fmt.Errorf("threshold %.1f вне диапазона [0, 100]", c.Threshold)
	}

	if c.CoverProfile == "" {
		return fmt.Errorf("coverProfile пустой — укажите coverprofile")
	}

	if _, err := os.Stat(c.CoverProfile); os.IsNotExist(err) {
		return fmt.Errorf("coverprofile %q не существует", c.CoverProfile)
	}

	for _, pattern := range c.ExcludeFiles {
		if pattern == "" {
			return fmt.Errorf("excludeFiles содержит пустой паттерн")
		}
	}

	return nil
}

// ==================== Helpers ====================

// pickNonEmpty возвращает первое непустое значение из переданных.
func pickNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

// pickNonZero возвращает первое ненулевое значение из переданных float64.
func pickNonZero(vals ...float64) float64 {
	for _, v := range vals {
		if v != 0 {
			return v
		}
	}
	return 0
}

// concatSlices объединяет несколько string-слайсов в один.
func concatSlices(slices ...[]string) []string {
	var result []string
	for _, s := range slices {
		result = append(result, s...)
	}
	return result
}

// dedup удаляет дубликаты из string-слайса, сохраняя порядок.
func dedup(s []string) []string {
	seen := make(map[string]struct{})
	var result []string
	for _, v := range s {
		if _, ok := seen[v]; !ok {
			seen[v] = struct{}{}
			result = append(result, v)
		}
	}
	return result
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
func parseModulePath(data []byte) string {
	scanner := bufio.NewScanner(strings.NewReader(string(data)))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "module ") {
			path := strings.TrimSpace(strings.TrimPrefix(line, "module "))
			return path
		}
	}
	return ""
}
