package config

import (
	"flag"
	"os"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestValidate_ExcludeFilesGlobValidation(t *testing.T) {
	tests := map[string]struct {
		excludeFiles []string
		expectError  bool
	}{
		"valid simple glob": {
			excludeFiles: []string{"**/*_test.go"},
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
		"valid directory glob": {
			excludeFiles: []string{"internal/**"},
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
			excludeFiles: []string{"*.go", "[bad", "**/*_test.go"},
			expectError:  true,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			cfg := Config{
				Base:         "origin/main",
				CoverProfile: "cover.out",
				Threshold:    80,
				ExcludeFiles: tt.excludeFiles,
			}

			// Создаём временный cover.out файл для валидации
			f, err := os.CreateTemp("", "cover.out")
			if err != nil {
				t.Fatal(err)
			}
			f.Close()
			defer os.Remove(f.Name())

			cfg.CoverProfile = f.Name()

			err = cfg.Validate()
			if tt.expectError {
				if err == nil {
					t.Errorf("expected error but got nil")
				}
			} else {
				if err != nil {
					t.Errorf("expected no error but got: %v", err)
				}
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
generate_markdown_summary: false
generate_json_report: false
`
	f, err := os.CreateTemp("", "config*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(f.Name())

	if _, err := f.WriteString(yamlContent); err != nil {
		t.Fatal(err)
	}
	f.Close()

	cfg, err := LoadYAML(f.Name())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.GenerateMarkdownSummary {
		t.Errorf("expected GenerateMarkdownSummary to be false, got true")
	}

	if cfg.GenerateJSONReport {
		t.Errorf("expected GenerateJSONReport to be false, got true")
	}
}

func TestMerge_GenerateFlags(t *testing.T) {
	first := Config{GenerateMarkdownSummary: false, GenerateJSONReport: false}
	second := Config{GenerateMarkdownSummary: true, GenerateJSONReport: false}
	third := Config{GenerateMarkdownSummary: false, GenerateJSONReport: true}

	merged := Merge(first, second, third)

	if !merged.GenerateMarkdownSummary {
		t.Errorf("expected GenerateMarkdownSummary to be true after merge")
	}

	if !merged.GenerateJSONReport {
		t.Errorf("expected GenerateJSONReport to be true after merge")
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

func TestApplyEnv_GenerateFlags(t *testing.T) {
	tests := map[string]struct {
		envMarkdown    string
		envJSON        string
		expectMD       bool
		expectJSON     bool
	}{
		"both true": {
			envMarkdown: "true",
			envJSON:     "true",
			expectMD:    true,
			expectJSON:  true,
		},
		"both false": {
			envMarkdown: "false",
			envJSON:     "false",
			expectMD:    false,
			expectJSON:  false,
		},
		"mixed": {
			envMarkdown: "1",
			envJSON:     "0",
			expectMD:    true,
			expectJSON:  false,
		},
		"empty no change": {
			envMarkdown: "",
			envJSON:     "",
			expectMD:    false,
			expectJSON:  false,
		},
		"case insensitive": {
			envMarkdown: "TRUE",
			envJSON:     "False",
			expectMD:    true,
			expectJSON:  false,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			os.Clearenv()
			if tt.envMarkdown != "" {
				os.Setenv("DIFF_COVER_GENERATE_MARKDOWN_SUMMARY", tt.envMarkdown)
			}
			if tt.envJSON != "" {
				os.Setenv("DIFF_COVER_GENERATE_JSON_REPORT", tt.envJSON)
			}

			cfg := Config{
				GenerateMarkdownSummary: false,
				GenerateJSONReport:      false,
			}
			cfg.ApplyEnv()

			if cfg.GenerateMarkdownSummary != tt.expectMD {
				t.Errorf("GenerateMarkdownSummary: got %v, want %v", cfg.GenerateMarkdownSummary, tt.expectMD)
			}
			if cfg.GenerateJSONReport != tt.expectJSON {
				t.Errorf("GenerateJSONReport: got %v, want %v", cfg.GenerateJSONReport, tt.expectJSON)
			}
		})
	}
}

func TestFlagCommandLine_GenerateFlags(t *testing.T) {
	tests := map[string]struct {
		args       []string
		expectMD   bool
		expectJSON bool
	}{
		"--md flag": {
			args:       []string{"--md"},
			expectMD:   true,
			expectJSON: false,
		},
		"--json flag": {
			args:       []string{"--json"},
			expectMD:   false,
			expectJSON: true,
		},
		"both flags": {
			args:       []string{"--md", "--json"},
			expectMD:   true,
			expectJSON: true,
		},
		"no flags": {
			args:       []string{},
			expectMD:   false,
			expectJSON: false,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Создаём временный cover.out файл в текущей директории
			tmpFile := "C:\\temp\\diff_coverage_gate_test_cover_" + name + ".out"
			if err := os.MkdirAll("C:\\temp", 0755); err != nil {
				t.Skipf("cannot create temp dir: %v", err)
			}
			f, err := os.Create(tmpFile)
			if err != nil {
				t.Fatal(err)
			}
			f.Close()
			defer os.Remove(tmpFile)

			// Сохраняем и восстанавливаем args
			oldArgs := os.Args
			defer func() { os.Args = oldArgs }()

			os.Args = append([]string{"test"}, tt.args...)

			// Сбрасываем флаги перед каждым тестом
			flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ContinueOnError)

			// Вызываем Init-логику вручную
			baseFlag := flag.String("base", "origin/main", "base branch for diff comparison")
			coverFlag := flag.String("cover", tmpFile, "coverage profile file")
			thresholdFlag := flag.Float64("threshold", 80.0, "minimum coverage threshold (0-100)")
			_ = baseFlag
			_ = coverFlag
			_ = thresholdFlag
			mdFlag := flag.Bool("md", false, "enable markdown summary for GitHub")
			jsonFlag := flag.Bool("json", false, "enable JSON report")

			if err := flag.CommandLine.Parse(os.Args[1:]); err != nil && err != flag.ErrHelp {
				t.Fatalf("failed to parse flags: %v", err)
			}

			cfg := DefaultConfig()
			cfg.Base = pickNonEmpty(*baseFlag, cfg.Base)
			if *coverFlag != "" {
				cfg.CoverProfile = *coverFlag
			}
			if *thresholdFlag != 80.0 {
				cfg.Threshold = *thresholdFlag
			}
			if *mdFlag {
				cfg.GenerateMarkdownSummary = true
			}
			if *jsonFlag {
				cfg.GenerateJSONReport = true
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
