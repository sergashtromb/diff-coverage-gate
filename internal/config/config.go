// Package config загружает и объединяет конфигурацию из нескольких источников:
// defaults → YAML-файл → флаги CLI → env-переменные.
//
// Приоритет источников (от низшего к высшему):
//   1. Defaults (жестко заданные значения)
//   2. YAML-конфиг (--config flag)
//   3. Флаги CLI (--threshold, --cover и т.д.)
//   4. Env-переменные (DIFF_COVER_*)
package config

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config содержит все параметры настройки программы.
type Config struct {
	// Base — базовая ветка/SHA для сравнения (origin/main, master, SHA).
	Base string

	// CoverProfiles — пути к coverprofile-файлам (cover.out, cover2.out).
	CoverProfiles []string

	// Threshold — общий порог покрытия в процентах (0-100).
	Threshold float64

	// ThresholdPackages — пороги покрытия по пакетам: "internal/domain" → 90.0.
	ThresholdPackages map[string]float64

	// Include — regex-паттерны для включения файлов.
	Include []string

	// Exclude — regex-паттерны для исключения файлов.
	Exclude []string

	// FailOnUninstrumented — если true, not_instrumented считается провалом.
	FailOnUninstrumented bool

	// Formats — форматы отчётов: text, json, markdown, html.
	Formats []string

	// OutDir — директория для записи отчётов.
	OutDir string

	// ConfigPath — путь к YAML-конфигу (для внутренних нужд).
	ConfigPath string

	// ModulePath — module path из go.mod (для нормализации путей в coverprofile).
	ModulePath string
}

// ==================== Defaults ====================

// DefaultConfig возвращает конфигурацию со значениями по умолчанию.
func DefaultConfig() Config {
	return Config{
		Base:                 "origin/main",
		Threshold:            80.0,
		FailOnUninstrumented: false,
		Formats:              []string{"text"},
		Include:              []string{},
		Exclude: []string{
			"_test\\.go$",
			"mock",
			"generated",
			"vendor",
			"\\.pb\\.go$",
			"_mock\\.go$",
		},
	}
}

// ==================== YAML Loading ====================

// yamlConfig — внутренняя структура для парсинга YAML.
type yamlConfig struct {
	Base                 string   `yaml:"base"`
	Cover                []string `yaml:"cover"`
	Threshold            *float64 `yaml:"threshold"`
	Packages             map[string]float64 `yaml:"packages"`
	Include              []string `yaml:"include"`
	Exclude              []string `yaml:"exclude"`
	FailOnUninstrumented *bool    `yaml:"fail_on_uninstrumented"`
	Formats              []string `yaml:"formats"`
	OutDir               string   `yaml:"out_dir"`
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
	if len(yc.Cover) > 0 {
		cfg.CoverProfiles = yc.Cover
	}
	if yc.Threshold != nil {
		cfg.Threshold = *yc.Threshold
	}
	if len(yc.Packages) > 0 {
		cfg.ThresholdPackages = yc.Packages
	}
	if len(yc.Include) > 0 {
		cfg.Include = yc.Include
	}
	if len(yc.Exclude) > 0 {
		cfg.Exclude = yc.Exclude
	}
	if yc.FailOnUninstrumented != nil {
		cfg.FailOnUninstrumented = *yc.FailOnUninstrumented
	}
	if len(yc.Formats) > 0 {
		cfg.Formats = yc.Formats
	}
	if yc.OutDir != "" {
		cfg.OutDir = yc.OutDir
	}

	return cfg, nil
}

// ==================== Merge ====================

// Merge объединяет несколько Config в один.
// Приоритет: first < second < third (переопределяет поля).
// Для slice-полей — конкатенация (без дубликатов для CoverProfiles и Formats).
// Для scalar-полей — значение из более приоритетного Config.
func Merge(first, second, third Config) Config {
	cfg := first

	cfg.Base = pickNonEmpty(third.Base, second.Base, first.Base)
	cfg.Threshold = pickNonZero(third.Threshold, second.Threshold, first.Threshold)
	cfg.CoverProfiles = dedup(concatSlices(first.CoverProfiles, second.CoverProfiles, third.CoverProfiles))
	cfg.ThresholdPackages = mergeMaps(first.ThresholdPackages, second.ThresholdPackages, third.ThresholdPackages)
	cfg.Include = concatSlices(first.Include, second.Include, third.Include)
	cfg.Exclude = concatSlices(first.Exclude, second.Exclude, third.Exclude)

	if third.FailOnUninstrumented || second.FailOnUninstrumented {
		cfg.FailOnUninstrumented = true
	}
	cfg.Formats = dedup(concatSlices(first.Formats, second.Formats, third.Formats))
	cfg.OutDir = pickNonEmpty(third.OutDir, second.OutDir, first.OutDir)
	cfg.ConfigPath = pickNonEmpty(third.ConfigPath, second.ConfigPath, first.ConfigPath)
	cfg.ModulePath = pickNonEmpty(third.ModulePath, second.ModulePath, first.ModulePath)

	return cfg
}

// ==================== Env ====================

// ApplyEnv применяет env-переменные к Config.
// Префикс: DIFF_COVER_
// Примеры:
//   DIFF_COVER_BASE=main
//   DIFF_COVER_THRESHOLD=90
//   DIFF_COVER_COVER=cover.out,cover2.out
//   DIFF_COVER_FORMATS=text,json
//   DIFF_COVER_FAIL_ON_UNINSTRUMENTED=true
//   DIFF_COVER_OUT_DIR=./reports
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
		c.CoverProfiles = splitCSV(v)
	}

	if v := os.Getenv("DIFF_COVER_FORMATS"); v != "" {
		c.Formats = dedup(splitCSV(v))
	}

	if v := os.Getenv("DIFF_COVER_FAIL_ON_UNINSTRUMENTED"); v != "" {
		if val, err := strconv.ParseBool(v); err == nil {
			c.FailOnUninstrumented = val
		}
	}

	if v := os.Getenv("DIFF_COVER_OUT_DIR"); v != "" {
		c.OutDir = v
	}

	if v := os.Getenv("DIFF_COVER_INCLUDE"); v != "" {
		c.Include = append(c.Include, splitCSV(v)...)
	}

	if v := os.Getenv("DIFF_COVER_EXCLUDE"); v != "" {
		c.Exclude = append(c.Exclude, splitCSV(v)...)
	}
}

// ==================== Validation ====================

// supportedFormats — список поддерживаемых форматов отчётов.
var supportedFormats = []string{"text", "json", "markdown", "html"}

// Validate проверяет корректность конфигурации.
// Возвращает error, если:
//   - Threshold вне диапазона [0, 100]
//   - CoverProfiles пустой
//   - CoverProfile файл не существует
//   - Formats содержит неизвестный формат
func (c *Config) Validate() error {
	if c.Threshold < 0 || c.Threshold > 100 {
		return fmt.Errorf("threshold %.1f вне диапазона [0, 100]", c.Threshold)
	}

	if len(c.CoverProfiles) == 0 {
		return fmt.Errorf("CoverProfiles пустой — укажите хотя бы один coverprofile")
	}

	for _, profile := range c.CoverProfiles {
		if _, err := os.Stat(profile); os.IsNotExist(err) {
			return fmt.Errorf("coverprofile %q не существует", profile)
		}
	}

	for _, format := range c.Formats {
		if !contains(supportedFormats, format) {
			return fmt.Errorf("неизвестный формат отчёта %q, поддерживаемые: %v", format, supportedFormats)
		}
	}

	return nil
}

// ==================== Load ====================

// Load загружает полную конфигурацию:
//   1. Defaults
//   2. YAML (если --config указан)
//   3. Merge
//   4. ApplyEnv
//   5. Validate
//   6. Автоопределение ModulePath из go.mod
func Load(configPath string) (Config, error) {
	defaults := DefaultConfig()
	yamlCfg, err := LoadYAML(configPath)
	if err != nil {
		return Config{}, fmt.Errorf("load yaml: %w", err)
	}

	cfg := Merge(defaults, yamlCfg, Config{})
	cfg.ApplyEnv()
	cfg.ModulePath = detectModulePath()

	if err := cfg.Validate(); err != nil {
		return Config{}, fmt.Errorf("validate config: %w", err)
	}

	return cfg, nil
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
	seen := make(map[string]struct{}, len(s))
	result := make([]string, 0, len(s))
	for _, v := range s {
		if _, ok := seen[v]; !ok {
			seen[v] = struct{}{}
			result = append(result, v)
		}
	}
	return result
}

// mergeMaps объединяет несколько string→float64 карт.
// Более приоритетная карта переопределяет ключи менее приоритетной.
func mergeMaps(maps ...map[string]float64) map[string]float64 {
	result := make(map[string]float64)
	for _, m := range maps {
		for k, v := range m {
			result[k] = v
		}
	}
	return result
}

// splitCSV разбивает строку по запятой,Trimming пробелов, фильтруя пустые.
func splitCSV(s string) []string {
	parts := strings.Split(s, ",")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			result = append(result, p)
		}
	}
	return result
}

// contains проверяет наличие строки в слайсе.
func contains(slice []string, item string) bool {
	return slices.Contains(slice, item)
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
			// Убираем комментарии и комментарии после пробела
			if idx := strings.IndexByte(path, '/'); idx >= 0 {
				// Это может быть comment после module path
				// Но в go.mod комментарий идёт с новой строки, так что это часть пути
			}
			return path
		}
	}
	return ""
}
