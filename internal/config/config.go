// Package config загружает и объединяет конфигурацию из нескольких источников:
// defaults → YAML-файл → env-переменные.
//
// Приоритет источников (от низшего к высшему):
//   1. Defaults (жестко заданные значения)
//   2. YAML-конфиг (--config flag)
//   3. Env-переменные (DIFF_COVER_*)
//
// Удалённые неиспользуемые поля:
//   - Base — diff парсит через exec.Command("git", "diff", ...) без параметров
//   - ThresholdPackages — передаётся в gate.CheckByPercent отдельно как map[string]int
//   - Include / Exclude — фильтрация файлов не реализована
//   - FailOnUninstrumented — логика не реализована
//   - Formats — все форматы отчётов генерируются
//   - OutDir — файлы не записываются
//   - ConfigPath — только для загрузки YAML
//
// Оставшиеся поля:
//   - CoverProfiles — пути к coverprofile-файлам (cover/parser.go)
//   - Threshold     — общий порог покрытия (gate.go)
//   - ModulePath    — module path из go.mod (cover/parser.go)
package config

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config содержит все параметры настройки программы.
type Config struct {
	// CoverProfiles — пути к coverprofile-файлам (cover.out, cover2.out).
	CoverProfiles []string

	// Threshold — общий порог покрытия в процентах (0-100).
	Threshold float64

	// ModulePath — module path из go.mod (для нормализации путей в coverprofile).
	ModulePath string
}

// ==================== Defaults ====================

// DefaultConfig возвращает конфигурацию со значениями по умолчанию.
func DefaultConfig() Config {
	return Config{
		Threshold: 80.0,
	}
}

// ==================== YAML Loading ====================

// yamlConfig — внутренняя структура для парсинга YAML.
type yamlConfig struct {
	Cover     []string  `yaml:"cover"`
	Threshold *float64  `yaml:"threshold"`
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

	if len(yc.Cover) > 0 {
		cfg.CoverProfiles = yc.Cover
	}
	if yc.Threshold != nil {
		cfg.Threshold = *yc.Threshold
	}

	return cfg, nil
}

// ==================== Merge ====================

// Merge объединяет несколько Config в один.
// Приоритет: first < second < third (переопределяет поля).
// Для slice-полей — конкатенация (без дубликатов для CoverProfiles).
// Для scalar-полей — значение из более приоритетного Config.
func Merge(first, second, third Config) Config {
	cfg := first
	cfg.Threshold = pickNonZero(third.Threshold, second.Threshold, first.Threshold)
	cfg.CoverProfiles = dedup(concatSlices(first.CoverProfiles, second.CoverProfiles, third.CoverProfiles))
	cfg.ModulePath = pickNonEmpty(third.ModulePath, second.ModulePath, first.ModulePath)
	return cfg
}

// ==================== Env ====================

// ApplyEnv применяет env-переменные к Config.
// Префикс: DIFF_COVER_
// Примеры:
//   DIFF_COVER_THRESHOLD=90
//   DIFF_COVER_COVER=cover.out,cover2.out
func (c *Config) ApplyEnv() {
	if v := os.Getenv("DIFF_COVER_THRESHOLD"); v != "" {
		if val, err := strconv.ParseFloat(v, 64); err == nil {
			c.Threshold = val
		}
	}

	if v := os.Getenv("DIFF_COVER_COVER"); v != "" {
		c.CoverProfiles = splitCSV(v)
	}
}

// ==================== Validation ====================

// Validate проверяет корректность конфигурации.
// Возвращает error, если:
//   - Threshold вне диапазона [0, 100]
//   - CoverProfiles пустой
//   - CoverProfile файл не существует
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

// splitCSV разбивает строку по запятой, trimming пробелов, фильтруя пустые.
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
