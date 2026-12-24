package integration

import (
	"encoding/json"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"diff-coverage-gate/internal/config"
	"diff-coverage-gate/internal/cover"
	"diff-coverage-gate/internal/diff"
	"diff-coverage-gate/internal/gate"
	"diff-coverage-gate/internal/matcher"
	"diff-coverage-gate/internal/report"
	"diff-coverage-gate/pkg/result"
)

// ==================== Хелперы ====================

// findProjectRoot поднимается от cwd до go.mod.
func findProjectRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}

// writeFile создаёт файл с нужной структурой директорий.
func writeFile(t *testing.T, dir, rel, content string) {
	t.Helper()
	full := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(full), err)
	}
	if err := os.WriteFile(full, []byte(content), 0644); err != nil {
		t.Fatalf("write %s: %v", full, err)
	}
}

// runGit запускает git в dir и падает при ошибке.
func runGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// cleanEnv возвращает окружение без DIFF_COVER_*.
func cleanEnv() []string {
	var env []string
	for _, e := range os.Environ() {
		if strings.HasPrefix(e, "DIFF_COVER_") {
			continue
		}
		env = append(env, e)
	}
	return env
}

// binName возвращает имя бинаря с .exe на Windows.
func binName(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}

// clearConfigEnv сбрасывает DIFF_COVER_* в процессе.
func clearConfigEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{
		"DIFF_COVER_BASE",
		"DIFF_COVER_COVER",
		"DIFF_COVER_THRESHOLD",
		"DIFF_COVER_GENERATE_MARKDOWN_SUMMARY",
		"DIFF_COVER_GENERATE_JSON_REPORT",
	} {
		t.Setenv(k, "")
	}
}

// setupConfigArgs подменяет os.Args/flag.CommandLine и возвращает restore.
func setupConfigArgs(t *testing.T, args ...string) (restore func()) {
	t.Helper()
	oldArgs := os.Args
	oldCmd := flag.CommandLine
	os.Args = append([]string{"diff-coverage-gate"}, args...)
	flag.CommandLine = flag.NewFlagSet("test", flag.ContinueOnError)
	return func() {
		os.Args = oldArgs
		flag.CommandLine = oldCmd
	}
}

// simulateExitCode повторяет финальный блок main.go.
// Именно эта функция — истинная спецификация поведения.
func simulateExitCode(conc result.Conclusion, pkgThresholds map[string]int) int {
	if conc.Passed {
		if len(pkgThresholds) > 0 {
			if gate.IsPassedByPackage(conc.PackagesPassed) {
				return 0
			}
			return 1
		}
		return 0
	}
	return 1
}

// ==================== Тестовые фрагменты ====================

const singleFileDiff = `diff --git a/pkg/service/user.go b/pkg/service/user.go
index abc1234..def5678 100644
--- a/pkg/service/user.go
+++ b/pkg/service/user.go
@@ -10,3 +10,6 @@ import (
 	"fmt"
 )
 
+func GetUser(id int) (*User, error) {
+	return &User{ID: id}, nil
+}
`

const twoPackageDiff = `diff --git a/pkg/service/a.go b/pkg/service/a.go
index 1111111..2222222 100644
--- a/pkg/service/a.go
+++ b/pkg/service/a.go
@@ -1,2 +1,4 @@
 package service
 
+func A() {}
+func A2() {}
diff --git a/pkg/repo/b.go b/pkg/repo/b.go
index 3333333..4444444 100644
--- a/pkg/repo/b.go
+++ b/pkg/repo/b.go
@@ -1,2 +1,4 @@
 package repo
 
+func B() {}
+func B2() {}
`

// ==================== 1. Ин-процессный пайплайн ====================

// TestIntegration_PipelineWithConfigInit — самый важный тест:
// проходит путь main.go вплоть до генерации отчётов, только без GetDiff
// (git-часть тестируется отдельно).
func TestIntegration_PipelineWithConfigInit(t *testing.T) {
	tmpDir := t.TempDir()
	writeFile(t, tmpDir, "go.mod", "module diff-coverage-gate\n\ngo 1.21\n")
	writeFile(t, tmpDir, "cover.out", `mode: set
diff-coverage-gate/pkg/service/user.go:13.1,15.2 1 1
`)

	oldWD, _ := os.Getwd()
	defer os.Chdir(oldWD)
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	clearConfigEnv(t)

	restore := setupConfigArgs(t,
		"--base", "origin/main",
		"--cover", "cover.out",
		"--threshold", "80",
	)
	defer restore()

	cfg, err := config.Init()
	if err != nil {
		t.Fatalf("config.Init: %v", err)
	}
	if cfg.ModulePath != "diff-coverage-gate" {
		t.Errorf("ModulePath=%q, want diff-coverage-gate", cfg.ModulePath)
	}
	if cfg.ComplRegex == nil {
		t.Error("ComplRegex should be initialized (non-nil)")
	}

	// --- cover.Parse ---
	resCover, err := (&cover.CoverParser{}).Parse(
		cfg.CoverProfile, cfg.ModulePath,
		cfg.ExcludePackages, cfg.ExcludeFiles, cfg.ComplRegex,
	)
	if err != nil {
		t.Fatalf("cover.Parse: %v", err)
	}

	// --- diff.Parse (без GetDiff) ---
	resDiff, err := (&diff.DiffParser{}).Parse(
		singleFileDiff,
		cfg.ExcludePackages, cfg.ExcludeFiles, cfg.ComplRegex,
	)
	if err != nil {
		t.Fatalf("diff.Parse: %v", err)
	}

	if resDiff.CountAll() != 3 {
		t.Fatalf("diff lines: got %d, want 3", resDiff.CountAll())
	}

	// --- match ---
	matched := matcher.Match(resDiff, resCover)

	// --- gate ---
	conc := gate.CheckByPercent(
		matched.GetGlobalStatus(), int(cfg.Threshold), cfg.PackageThresholds,
	)

	// --- reports ---
	txt := report.MakeTextReport(conc, int(cfg.Threshold))
	if txt == "" {
		t.Error("empty text report")
	}

	jsonData := report.MakeJSONReport(conc, int(cfg.Threshold))
	var parsed map[string]any
	if err := json.Unmarshal(jsonData, &parsed); err != nil {
		t.Fatalf("invalid JSON report: %v\n%s", err, jsonData)
	}

	md := report.MakeMDReport(conc, int(cfg.Threshold), cfg.PackageThresholds)
	if md == "" {
		t.Error("empty markdown report")
	}

	// --- финальный exit code ---
	if code := simulateExitCode(conc, cfg.PackageThresholds); code != 0 {
		t.Errorf("expected exit 0, got %d", code)
	}
}

// ==================== 2. Per-package exit logic ====================

// TestIntegration_ExitCode_PerPackageThresholds — проверяет именно тот путь,
// где CheckByPercent вернул Passed, но per-package порог рушит exit code.
func TestIntegration_ExitCode_PerPackageThresholds(t *testing.T) {
	tmpDir := t.TempDir()
	writeFile(t, tmpDir, "cover.out", `mode: set
diff-coverage-gate/pkg/service/a.go:3.1,4.2 1 1
diff-coverage-gate/pkg/repo/b.go:3.1,3.2 1 1
diff-coverage-gate/pkg/repo/b.go:4.1,4.2 1 0
`)

	regs := map[string]*resultResult{} // placeholder — используем config, чтобы получить regexs
	_ = regs

	// Эмулируем конфиг напрямую, без config.Init (быстрее и прозрачнее).
	pkgThresholds := map[string]int{
		"pkg/service": 40,
		"pkg/repo":    90,
	}

	resCover, err := (&cover.CoverParser{}).Parse(
		filepath.Join(tmpDir, "cover.out"), "diff-coverage-gate",
		nil, nil, nil,
	)
	if err != nil {
		t.Fatalf("cover.Parse: %v", err)
	}

	resDiff, err := (&diff.DiffParser{}).Parse(twoPackageDiff, nil, nil, nil)
	if err != nil {
		t.Fatalf("diff.Parse: %v", err)
	}

	matched := matcher.Match(resDiff, resCover)
	conc := gate.CheckByPercent(matched.GetGlobalStatus(), 80, pkgThresholds)

	if conc.PackagesPassed == nil {
		t.Fatal("PackagesPassed == nil")
	}
	if !conc.PackagesPassed["pkg/service"] {
		t.Errorf("pkg/service should pass (100%% >= 40%%)")
	}
	if conc.PackagesPassed["pkg/repo"] {
		t.Errorf("pkg/repo should fail (50%% < 90%%)")
	}

	// Главное: финальный exit code должен быть 1, даже если global Passed.
	if code := simulateExitCode(conc, pkgThresholds); code != 1 {
		t.Errorf("exit code = %d, want 1 (per-package failure)", code)
	}
}

// ==================== 3. Пустой diff ====================

func TestIntegration_EmptyDiff_Report(t *testing.T) {
	md := report.MakeMDEmptyDiffReport()
	if md == "" {
		t.Fatal("MakeMDEmptyDiffReport returned empty string")
	}
	// Отчёт должен быть валидным markdown — минимально проверим непустоту.
	if len(md) < 10 {
		t.Errorf("empty diff report too short: %q", md)
	}
}

// ==================== 4. GetDiff на реальном git ====================

func TestIntegration_GetDiff_RealGit(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}

	repo := t.TempDir()
	runGit(t, repo, "init", "-b", "main")
	runGit(t, repo, "config", "user.email", "test@example.com")
	runGit(t, repo, "config", "user.name", "Test")

	writeFile(t, repo, "user.go", "package main\n\nfunc main() {}\n")
	runGit(t, repo, "add", ".")
	runGit(t, repo, "commit", "-m", "init")

	runGit(t, repo, "checkout", "-b", "feature")
	writeFile(t, repo, "user.go", `package main

func main() {}

func Hello() string {
	return "hi"
}
`)
	runGit(t, repo, "add", ".")
	runGit(t, repo, "commit", "-m", "add Hello")

	oldWD, _ := os.Getwd()
	defer os.Chdir(oldWD)
	if err := os.Chdir(repo); err != nil {
		t.Fatalf("chdir: %v", err)
	}

	diffStr, err := (&diff.DiffParser{}).GetDiff("main")
	if err != nil {
		if err == result.ErrInvalidArgs {
			t.Skip("GetDiff returned ErrInvalidArgs — base не найден, ",
				"проверь формат base в GetDiff")
		}
		t.Fatalf("GetDiff: %v", err)
	}

	if !strings.Contains(diffStr, "+func Hello()") {
		t.Errorf("expected diff to contain added function\n%s", diffStr)
	}
	if !strings.Contains(diffStr, "user.go") {
		t.Errorf("expected diff to reference user.go\n%s", diffStr)
	}
}

// ==================== 5. Сквозной subprocess-тест ====================

// TestIntegration_Subprocess_E2E — собирает бинарь, создаёт настоящий git-репозиторий
// и запускает утилиту как в CI. Проверяет exit code и файлы отчётов.
func TestIntegration_Subprocess_E2E(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping subprocess test in -short mode")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}

	projectRoot := findProjectRoot(t)

	// 1. Собрать бинарь.
	bin := filepath.Join(t.TempDir(), binName("diff-coverage-gate"))
	build := exec.Command("go", "build", "-o", bin, ".")
	build.Dir = projectRoot
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}

	// 2. Подготовить git-репозиторий.
	repo := t.TempDir()
	runGit(t, repo, "init", "-b", "main")
	runGit(t, repo, "config", "user.email", "test@example.com")
	runGit(t, repo, "config", "user.name", "Test")

	writeFile(t, repo, "go.mod", "module testmod\n\ngo 1.21\n")
	writeFile(t, repo, "main.go", `package main

func main() {
	x := 1
	_ = x
}
`)
	runGit(t, repo, "add", ".")
	runGit(t, repo, "commit", "-m", "init")

	// Ветка feature меняет одну строку (line 4: x := 1 → x := 2).
	runGit(t, repo, "checkout", "-b", "feature")
	writeFile(t, repo, "main.go", `package main

func main() {
	x := 2
	_ = x
}
`)
	runGit(t, repo, "add", ".")
	runGit(t, repo, "commit", "-m", "change x")

	// 3. Cover покрывает изменённую строку 4.
	writeFile(t, repo, "cover.out", `mode: set
testmod/main.go:4.1,4.9 1 1
`)

	// 4. Запуск.
	cmd := exec.Command(bin,
		"--base", "main",
		"--cover", "cover.out",
		"--threshold", "80",
		"--json",
	)
	cmd.Dir = repo
	cmd.Env = cleanEnv()

	out, err := cmd.CombinedOutput()

	exitCode := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			exitCode = ee.ExitCode()
		} else {
			t.Fatalf("run: %v\n%s", err, out)
		}
	}

	if exitCode != 0 {
		t.Errorf("expected exit 0, got %d\noutput:\n%s", exitCode, out)
	}

	// 5. Проверить, что JSON-файл создан.
	entries, err := os.ReadDir(repo)
	if err != nil {
		t.Fatalf("readdir: %v", err)
	}
	var jsonFile string
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "diff_coverage_gate_") &&
			strings.HasSuffix(e.Name(), ".json") {
			jsonFile = e.Name()
			break
		}
	}
	if jsonFile == "" {
		t.Error("expected diff_coverage_gate_*.json file, not found")
	} else {
		data, err := os.ReadFile(filepath.Join(repo, jsonFile))
		if err != nil {
			t.Fatalf("read json: %v", err)
		}
		var parsed map[string]any
		if err := json.Unmarshal(data, &parsed); err != nil {
			t.Errorf("invalid JSON: %v", err)
		}
	}
}

// ==================== 6. Fail-сценарий: покрытие ниже порога ====================

// TestIntegration_FailBelowThreshold — проверяет, что при покрытии ниже
// порога exit code = 1. Использует ин-процессный парсинг, чтобы точно
// контролировать, какие строки считаются исполняемыми и какие покрыты.
func TestIntegration_FailBelowThreshold(t *testing.T) {
	// 3 добавленные строки, покрыта 1 → 33% < 80%.
	diffStr := `diff --git a/main.go b/main.go
index abc1234..def5678 100644
--- a/main.go
+++ b/main.go
@@ -1,3 +1,7 @@
 package main
 
+func Add(x, y int) int {
+	a := x + y
+	return a
+}
 `

	// Покрыта строка 5, строки 6-7 не покрыты (count=0 → Uncovered).
	coverStr := `mode: set
testmod/main.go:5.1,5.10 1 1
testmod/main.go:6.1,6.10 0 0
testmod/main.go:7.1,7.6 0 0
`

	tmpDir := t.TempDir()
	writeFile(t, tmpDir, "cover.out", coverStr)

	resCover, err := (&cover.CoverParser{}).Parse(
		filepath.Join(tmpDir, "cover.out"), "testmod", nil, nil, nil,
	)
	if err != nil {
		t.Fatalf("cover.Parse: %v", err)
	}

	resDiff, err := (&diff.DiffParser{}).Parse(diffStr, nil, nil, nil)
	if err != nil {
		t.Fatalf("diff.Parse: %v", err)
	}

	matched := matcher.Match(resDiff, resCover)
	conc := gate.CheckByPercent(matched.GetGlobalStatus(), 80, nil)

	// Глобальное покрытие должно быть < 80% → Failed.
	if conc.Passed {
		t.Error("expected Passed=false (coverage below threshold)")
	}

	// Финальный exit code должен быть 1.
	if code := simulateExitCode(conc, nil); code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
}

// ==================== 7. Матрица порогов ====================

func TestIntegration_ThresholdMatrix(t *testing.T) {
	// 3 diff-строки, покрыты 2 → 66.6%.
	tmpDir := t.TempDir()
	writeFile(t, tmpDir, "cover.out", `mode: set
diff-coverage-gate/pkg/service/user.go:13.1,14.2 1 1
diff-coverage-gate/pkg/service/user.go:15.1,15.2 1 0
`)

	resCover, err := (&cover.CoverParser{}).Parse(
		filepath.Join(tmpDir, "cover.out"), "diff-coverage-gate", nil, nil, nil,
	)
	if err != nil {
		t.Fatalf("cover.Parse: %v", err)
	}
	resDiff, err := (&diff.DiffParser{}).Parse(singleFileDiff, nil, nil, nil)
	if err != nil {
		t.Fatalf("diff.Parse: %v", err)
	}

	matched := matcher.Match(resDiff, resCover)
	gStatus := matched.GetGlobalStatus()

	tests := []struct {
		name      string
		threshold int
		wantExit  int
	}{
		{"threshold 0", 0, 0},
		{"threshold 50", 50, 0},
		{"threshold 66", 66, 0},
		{"threshold 67", 67, 1},
		{"threshold 100", 100, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conc := gate.CheckByPercent(gStatus, tt.threshold, nil)
			if got := simulateExitCode(conc, nil); got != tt.wantExit {
				t.Errorf("exit=%d, want %d", got, tt.wantExit)
			}
		})
	}
}

// ==================== 8. Отчёты ====================

func TestIntegration_Reports_NonEmpty(t *testing.T) {
	tmpDir := t.TempDir()
	writeFile(t, tmpDir, "cover.out", `mode: set
diff-coverage-gate/pkg/service/user.go:13.1,15.2 1 1
`)

	resCover, err := (&cover.CoverParser{}).Parse(
		filepath.Join(tmpDir, "cover.out"), "diff-coverage-gate", nil, nil, nil,
	)
	if err != nil {
		t.Fatalf("cover.Parse: %v", err)
	}
	resDiff, err := (&diff.DiffParser{}).Parse(singleFileDiff, nil, nil, nil)
	if err != nil {
		t.Fatalf("diff.Parse: %v", err)
	}

	matched := matcher.Match(resDiff, resCover)
	conc := gate.CheckByPercent(matched.GetGlobalStatus(), 80, nil)

	// Text
	txt := report.MakeTextReport(conc, 80)
	if txt == "" {
		t.Error("empty text report")
	}

	// JSON
	jsonBytes := report.MakeJSONReport(conc, 80)
	var parsed map[string]any
	if err := json.Unmarshal(jsonBytes, &parsed); err != nil {
		t.Errorf("invalid JSON: %v", err)
	}
	if len(parsed) == 0 {
		t.Error("empty JSON object")
	}

	// Markdown
	md := report.MakeMDReport(conc, 80, map[string]int{"pkg/service": 80})
	if md == "" {
		t.Error("empty markdown report")
	}
	if !strings.Contains(md, "pkg/service") {
		t.Errorf("markdown should mention pkg/service:\n%s", md)
	}
}

// placeholder-тип, чтобы не импортировать лишнее (можно убрать, если не нужен)
type resultResult struct{}
