package config

import (
	"flag"
	"os"
	"path/filepath"
	"testing"

	"gopkg.in/yaml.v3"
)

func createTempCover(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "cover.out")
	if err := os.WriteFile(path, []byte("mode: set\n"), 0644); err != nil {
		t.Fatalf("failed to create temp cover file: %v", err)
	}
	return path
}

func TestValidate_ExcludeFilesGlobValidation(t *testing.T) {
	coverPath := createTempCover(t)

	tests := map[string]struct {
		excludeFiles []string
		expectError  bool
	}{
		"valid simple glob": {
			excludeFiles: []string{"*_test.go"},
			expectError:  false,
		},
		"valid exact path": {
			excludeFiles: []string{"internal/handler/handler.go"},
			expectError:  false,
		},
		"valid wildcard": {
			excludeFiles: []string{"*.go"},
			expectError:  false,
		},
		"unclosed bracket": {
			excludeFiles: []string{"[invalid*.go"},
			expectError:  true,
		},
		"empty pattern": {
			excludeFiles: []string{""},
			expectError:  true,
		},
		"mixed valid and invalid": {
			excludeFiles: []string{"*.go", "[bad", "*_test.go"},
			expectError:  true,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			cfg := Config{
				Base:         "origin/main",
				CoverProfile: coverPath,
				Threshold:    80,
				ExcludeFiles: tt.excludeFiles,
			}

			err := cfg.Validate()
			if tt.expectError && err == nil {
				t.Errorf("expected error but got nil")
			}
			if !tt.expectError && err != nil {
				t.Errorf("expected no error but got: %v", err)
			}
		})
	}
}

func TestValidate_PackageThresholds(t *testing.T) {
	coverPath := createTempCover(t)

	tests := map[string]struct {
		pkgThresholds map[string]int
		expectError   bool
	}{
		"valid thresholds": {
			pkgThresholds: map[string]int{"internal/auth": 90, "internal/zero": 0, "internal/full": 100},
			expectError:   false,
		},
		"negative threshold": {
			pkgThresholds: map[string]int{"internal/auth": -5},
			expectError:   true,
		},
		"threshold above 100": {
			pkgThresholds: map[string]int{"internal/auth": 105},
			expectError:   true,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			cfg := Config{
				Base:              "origin/main",
				CoverProfile:      coverPath,
				Threshold:         80,
				PackageThresholds: tt.pkgThresholds,
			}

			err := cfg.Validate()
			if tt.expectError && err == nil {
				t.Errorf("expected error but got nil")
			}
			if !tt.expectError && err != nil {
				t.Errorf("expected no error but got: %v", err)
			}
		})
	}
}

func TestDefaultConfig_GenerateFlags(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.GenerateMarkdownSummary {
		t.Errorf("expected GenerateMarkdownSummary to be false by default")
	}

	if cfg.GenerateJSONReport {
		t.Errorf("expected GenerateJSONReport to be false by default")
	}
}

func TestLoadYAML_GenerateFlags(t *testing.T) {
	yamlContent := `
base: main
threshold: 0
generate_markdown_summary: false
generate_json_report: true
`
	yamlPath := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(yamlPath, []byte(yamlContent), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadYAML(yamlPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Base != "main" {
		t.Errorf("Base: got %q, want %q", cfg.Base, "main")
	}
	if cfg.Threshold != 0 {
		t.Errorf("Threshold: got %v, want 0", cfg.Threshold)
	}
	if cfg.GenerateMarkdownSummary {
		t.Errorf("expected GenerateMarkdownSummary to be false, got true")
	}
	if !cfg.GenerateJSONReport {
		t.Errorf("expected GenerateJSONReport to be true, got false")
	}
}

func TestYAMLConfig_StructTag(t *testing.T) {
	yamlContent := `
generate_markdown_summary: true
generate_json_report: true
`
	var yc yamlConfig
	if err := yaml.Unmarshal([]byte(yamlContent), &yc); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if yc.GenerateMarkdownSummary == nil || !*yc.GenerateMarkdownSummary {
		t.Errorf("expected GenerateMarkdownSummary to be true")
	}

	if yc.GenerateJSONReport == nil || !*yc.GenerateJSONReport {
		t.Errorf("expected GenerateJSONReport to be true")
	}
}

func TestApplyEnv(t *testing.T) {
	tests := map[string]struct {
		envVars     map[string]string
		initialMD   bool
		initialJSON bool
		expectMD    bool
		expectJSON  bool
		expectTh    float64
		expectError bool
	}{
		"both true": {
			envVars: map[string]string{
				"DIFF_COVER_GENERATE_MARKDOWN_SUMMARY": "true",
				"DIFF_COVER_GENERATE_JSON_REPORT":      "true",
			},
			expectMD:   true,
			expectJSON: true,
			expectTh:   80,
		},
		"override true with false": {
			envVars: map[string]string{
				"DIFF_COVER_GENERATE_MARKDOWN_SUMMARY": "false",
				"DIFF_COVER_GENERATE_JSON_REPORT":      "0",
			},
			initialMD:   true,
			initialJSON: true,
			expectMD:    false,
			expectJSON:  false,
			expectTh:    80,
		},
		"mixed and threshold": {
			envVars: map[string]string{
				"DIFF_COVER_GENERATE_MARKDOWN_SUMMARY": "1",
				"DIFF_COVER_GENERATE_JSON_REPORT":      "False",
				"DIFF_COVER_THRESHOLD":                 "92.5",
			},
			expectMD:   true,
			expectJSON: false,
			expectTh:   92.5,
		},
		"empty no change": {
			envVars:    map[string]string{},
			initialMD:  true,
			expectMD:   true,
			expectJSON: false,
			expectTh:   80,
		},
		"invalid threshold returns error": {
			envVars: map[string]string{
				"DIFF_COVER_THRESHOLD": "not-a-number",
			},
			expectError: true,
		},
		"invalid bool returns error": {
			envVars: map[string]string{
				"DIFF_COVER_GENERATE_MARKDOWN_SUMMARY": "treu",
			},
			expectError: true,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Очищаем возможные переменные окружения проекта перед запуском подтеста
			for _, k := range []string{
				"DIFF_COVER_BASE",
				"DIFF_COVER_COVER",
				"DIFF_COVER_THRESHOLD",
				"DIFF_COVER_GENERATE_MARKDOWN_SUMMARY",
				"DIFF_COVER_GENERATE_JSON_REPORT",
			} {
				t.Setenv(k, "")
			}

			for k, v := range tt.envVars {
				t.Setenv(k, v)
			}

			cfg := Config{
				Threshold:               80,
				GenerateMarkdownSummary: tt.initialMD,
				GenerateJSONReport:      tt.initialJSON,
			}
			err := cfg.ApplyEnv()

			if tt.expectError {
				if err == nil {
					t.Errorf("expected error but got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if cfg.GenerateMarkdownSummary != tt.expectMD {
				t.Errorf("GenerateMarkdownSummary: got %v, want %v", cfg.GenerateMarkdownSummary, tt.expectMD)
			}
			if cfg.GenerateJSONReport != tt.expectJSON {
				t.Errorf("GenerateJSONReport: got %v, want %v", cfg.GenerateJSONReport, tt.expectJSON)
			}
			if cfg.Threshold != tt.expectTh {
				t.Errorf("Threshold: got %v, want %v", cfg.Threshold, tt.expectTh)
			}
		})
	}
}

func TestInit_PriorityAndFlags(t *testing.T) {
	coverPath := createTempCover(t)
	yamlPath := filepath.Join(t.TempDir(), "config.yaml")

	yamlContent := `
base: yaml-branch
threshold: 70
generate_markdown_summary: true
generate_json_report: true
`
	if err := os.WriteFile(yamlPath, []byte(yamlContent), 0644); err != nil {
		t.Fatal(err)
	}

	tests := map[string]struct {
		args        []string
		envVars     map[string]string
		expectBase  string
		expectTh    float64
		expectMD    bool
		expectJSON  bool
		expectError bool
	}{
		"flags override env and yaml": {
			args: []string{
				"--config", yamlPath,
				"--cover", coverPath,
				"--base", "flag-branch",
				"--threshold", "0",
				"--md=false",
			},
			envVars: map[string]string{
				"DIFF_COVER_BASE":                      "env-branch",
				"DIFF_COVER_THRESHOLD":                 "85",
				"DIFF_COVER_GENERATE_MARKDOWN_SUMMARY": "true",
			},
			expectBase: "flag-branch",
			expectTh:   0,     // флаг 0 переопределяет env 85
			expectMD:   false, // флаг false переопределяет env true
			expectJSON: true,  // взято из YAML
		},
		"env overrides yaml when flags not passed": {
			args: []string{
				"--config", yamlPath,
				"--cover", coverPath,
			},
			envVars: map[string]string{
				"DIFF_COVER_BASE":                 "env-branch",
				"DIFF_COVER_GENERATE_JSON_REPORT": "false",
			},
			expectBase: "env-branch",
			expectTh:   70,    // взято из YAML
			expectMD:   true,  // взято из YAML
			expectJSON: false, // env false переопределяет YAML true
		},
		"explicit missing config returns error": {
			args: []string{
				"--config", filepath.Join(t.TempDir(), "missing.yaml"),
				"--cover", coverPath,
			},
			expectError: true,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			for _, k := range []string{
				"DIFF_COVER_BASE",
				"DIFF_COVER_COVER",
				"DIFF_COVER_THRESHOLD",
				"DIFF_COVER_GENERATE_MARKDOWN_SUMMARY",
				"DIFF_COVER_GENERATE_JSON_REPORT",
			} {
				t.Setenv(k, "")
			}
			for k, v := range tt.envVars {
				t.Setenv(k, v)
			}

			oldArgs := os.Args
			oldCmd := flag.CommandLine
			defer func() {
				os.Args = oldArgs
				flag.CommandLine = oldCmd
			}()

			os.Args = append([]string{"diff-cover"}, tt.args...)
			flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ContinueOnError)

			cfg, err := Init()
			if tt.expectError {
				if err == nil {
					t.Errorf("expected error but got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if cfg.Base != tt.expectBase {
				t.Errorf("Base: got %q, want %q", cfg.Base, tt.expectBase)
			}
			if cfg.Threshold != tt.expectTh {
				t.Errorf("Threshold: got %v, want %v", cfg.Threshold, tt.expectTh)
			}
			if cfg.GenerateMarkdownSummary != tt.expectMD {
				t.Errorf("GenerateMarkdownSummary: got %v, want %v", cfg.GenerateMarkdownSummary, tt.expectMD)
			}
			if cfg.GenerateJSONReport != tt.expectJSON {
				t.Errorf("GenerateJSONReport: got %v, want %v", cfg.GenerateJSONReport, tt.expectJSON)
			}
		})
	}
}

func TestInit_PopulatesCompiledRegex(t *testing.T) {
	coverPath := createTempCover(t)
	yamlPath := filepath.Join(t.TempDir(), "config.yaml")

	yamlContent := `
base: main
threshold: 80
exclude:
  files:
    - "*_test.go"
    - "internal/mocks/*.go"
`
	if err := os.WriteFile(yamlPath, []byte(yamlContent), 0644); err != nil {
		t.Fatal(err)
	}

	oldArgs := os.Args
	oldCmd := flag.CommandLine
	defer func() {
		os.Args = oldArgs
		flag.CommandLine = oldCmd
	}()

	os.Args = []string{"diff-cover", "--config", yamlPath, "--cover", coverPath}
	flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ContinueOnError)

	cfg, err := Init()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.ComplRegex == nil {
		t.Fatal("expected ComplRegex to be populated, got nil")
	}

	if len(cfg.ComplRegex) != 2 {
		t.Fatalf("expected 2 compiled regex, got %d", len(cfg.ComplRegex))
	}

	if cfg.ComplRegex["*_test.go"] == nil {
		t.Error("expected compiled regex for \"*_test.go\", got nil")
	}

	if cfg.ComplRegex["internal/mocks/*.go"] == nil {
		t.Error("expected compiled regex for \"internal/mocks/*.go\", got nil")
	}

	if cfg.ComplRegex["nonexistent.go"] != nil {
		t.Error("expected nil for non-existing pattern, got compiled regex")
	}
}

func TestParseModulePath(t *testing.T) {
	tests := map[string]struct {
		goMod string
		want  string
	}{
		"standard module": {
			goMod: "module github.com/example/app\n\ngo 1.22\n",
			want:  "github.com/example/app",
		},
		"module with trailing comment": {
			goMod: "module github.com/example/app // main module\n",
			want:  "github.com/example/app",
		},
		"missing module directive": {
			goMod: "go 1.22\n",
			want:  "",
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got := parseModulePath([]byte(tt.goMod))
			if got != tt.want {
				t.Errorf("parseModulePath: got %q, want %q", got, tt.want)
			}
		})
	}
}
