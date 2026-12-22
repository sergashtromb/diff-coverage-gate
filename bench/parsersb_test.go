package bench

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"runtime/pprof"
	"strings"
	"sync"
	"testing"

	cover "diff-coverage-gate/internal/cover"
	diff "diff-coverage-gate/internal/diff"
	"diff-coverage-gate/pkg/result"
)

func buildBenchRegexMap(patterns []string) map[string]*regexp.Regexp {
	regs := make(map[string]*regexp.Regexp)
	for _, p := range patterns {
		regs[p] = regexp.MustCompile(result.ConvertPattern(p))
		regs[p] = regexp.MustCompile(result.ConvertPattern(p))
		if strings.Contains(p, "**") {
			basenamePattern := strings.TrimPrefix(p, "**/")
			regs[basenamePattern] = regexp.MustCompile(result.ConvertPattern(basenamePattern))
		}
	}
	return regs
}

func BenchmarkParserDiffGit(b *testing.B) {
	// Создаём реалистичный git diff с несколькими файлами и ханками
	diffStr := `diff --git a/pkg/service/user.go b/pkg/service/user.go
index abc1234..def5678 100644
--- a/pkg/service/user.go
+++ b/pkg/service/user.go
@@ -10,3 +10,6 @@ import (
 	"fmt"
 )
 
+func GetUser(id int) (*User, error) {
+	return &User{ID: id}, nil
+}
diff --git a/pkg/repository/user_repo.go b/pkg/repository/user_repo.go
index 1112233..445566 100644
--- a/pkg/repository/user_repo.go
+++ b/pkg/repository/user_repo.go
@@ -5,3 +5,8 @@ import (
 	"context"
 )
 
+type UserRepo struct {
+	db *sql.DB
+}
+
+func NewUserRepo(db *sql.DB) *UserRepo {
+	return &UserRepo{db: db}
+}
diff --git a/internal/handler/user_handler.go b/internal/handler/user_handler.go
index aaa1111~bbb2222 100644
--- a/internal/handler/user_handler.go
+++ b/internal/handler/user_handler.go
@@ -1,3 +1,5 @@
 package handler
+
+import "net/http"
 
@@ -20,3 +22,10 @@ func (h *Handler) Handle(w http.ResponseWriter, r *http.Request) {
 		return
 	}
+
+	resp := map[string]any{
+		"user": user,
+		"ok":   true,
+	}
+	json.NewEncoder(w).Encode(resp)
+}
`

	excludedPacks := []string{
		"diff-coverage-gate/pkg/mock",
		"diff-coverage-gate/internal/testutil",
	}

	excludedFiles := []string{
		"**/*_test.go",
		"**/mock_*.go",
	}

	parser := &diff.DiffParser{}
	regs := buildBenchRegexMap(excludedFiles)
	b.ResetTimer()
	startProfile(b)
	for i := 0; i < b.N; i++ {
		lines, err := parser.Parse(diffStr, excludedPacks, excludedFiles, regs)
		if err != nil {
			b.Fatalf("Parse error: %v", err)
		}
		if lines.CountAll() == 0 {
			b.Fatal("expected non-zero line count")
		}
	}
}

func BenchmarkParserCover(b *testing.B) {
	coverData := `mode: set
diff-coverage-gate/pkg/service/user.go:10.26,12.34 1 1
diff-coverage-gate/pkg/service/user.go:13.2,15.12 2 1
diff-coverage-gate/pkg/service/user.go:16.42,16.50 1 0
diff-coverage-gate/pkg/repository/user_repo.go:5.22,8.2 1 1
diff-coverage-gate/pkg/repository/user_repo.go:10.35,12.29 1 1
diff-coverage-gate/pkg/repository/user_repo.go:13.2,13.10 1 0
diff-coverage-gate/internal/handler/user_handler.go:1.17,4.10 1 1
diff-coverage-gate/internal/handler/user_handler.go:6.58,8.16 1 1
diff-coverage-gate/internal/handler/user_handler.go:10.2,12.10 2 0
diff-coverage-gate/internal/handler/user_handler.go:14.35,16.20 1 1
`

	coverFile, err := os.CreateTemp("", "coverage-*.out")
	if err != nil {
		b.Fatalf("create temp file: %v", err)
	}
	coverFile.Close()
	tmpPath := coverFile.Name()

	if err := os.WriteFile(tmpPath, []byte(coverData), 0600); err != nil {
		b.Fatalf("write temp file: %v", err)
	}
	defer os.Remove(tmpPath)

	modulName := "diff-coverage-gate"

	excludedPacks := []string{
		"diff-coverage-gate/pkg/mock",
		"diff-coverage-gate/internal/testutil",
	}

	excludedFiles := []string{
		"**/*_test.go",
		"**/mock_*.go",
	}

	parser := &cover.CoverParser{}

	regs := buildBenchRegexMap(excludedFiles)

	b.ResetTimer()
	startProfile(b)
	for i := 0; i < b.N; i++ {
		lines, err := parser.Parse(tmpPath, modulName, excludedPacks, excludedFiles, regs)
		if err != nil {
			b.Fatalf("Parse error: %v", err)
		}
		if lines.CountAll() == 0 {
			b.Fatal("expected non-zero line count")
		}
	}
}

func BenchmarkParserFullPipeline(b *testing.B) {
	diffStr := `diff --git a/pkg/service/user.go b/pkg/service/user.go
index abc1234..def5678 100644
--- a/pkg/service/user.go
+++ b/pkg/service/user.go
@@ -10,3 +10,6 @@ import (
 	"fmt"
 )
 
+func GetUser(id int) (*User, error) {
+	return &User{ID: id}, nil
+}
diff --git a/pkg/repository/user_repo.go b/pkg/repository/user_repo.go
index 1112233..445566 100644
--- a/pkg/repository/user_repo.go
+++ b/pkg/repository/user_repo.go
@@ -5,3 +5,8 @@ import (
 	"context"
 )
 
+type UserRepo struct {
+	db *sql.DB
+}
+
+func NewUserRepo(db *sql.DB) *UserRepo {
+	return &UserRepo{db: db}
+}
diff --git a/internal/handler/user_handler.go b/internal/handler/user_handler.go
index aaa1111~bbb2222 100644
--- a/internal/handler/user_handler.go
+++ b/internal/handler/user_handler.go
@@ -1,3 +1,5 @@
 package handler
+
+import "net/http"
 
@@ -20,3 +22,10 @@ func (h *Handler) Handle(w http.ResponseWriter, r *http.Request) {
 		return
 	}
+
+	resp := map[string]any{
+		"user": user,
+		"ok":   true,
+	}
+	json.NewEncoder(w).Encode(resp)
+}
`

	coverData := `mode: set
diff-coverage-gate/pkg/service/user.go:10.26,12.34 1 1
diff-coverage-gate/pkg/service/user.go:13.2,15.12 2 1
diff-coverage-gate/pkg/service/user.go:16.42,16.50 1 0
diff-coverage-gate/pkg/repository/user_repo.go:5.22,8.2 1 1
diff-coverage-gate/pkg/repository/user_repo.go:10.35,12.29 1 1
diff-coverage-gate/pkg/repository/user_repo.go:13.2,13.10 1 0
diff-coverage-gate/internal/handler/user_handler.go:1.17,4.10 1 1
diff-coverage-gate/internal/handler/user_handler.go:6.58,8.16 1 1
diff-coverage-gate/internal/handler/user_handler.go:10.2,12.10 2 0
diff-coverage-gate/internal/handler/user_handler.go:14.35,16.20 1 1
`

	coverFile, err := os.CreateTemp("", "coverage-*.out")
	if err != nil {
		b.Fatalf("create temp file: %v", err)
	}
	coverFile.Close()
	tmpPath := coverFile.Name()

	if err := os.WriteFile(tmpPath, []byte(coverData), 0600); err != nil {
		b.Fatalf("write temp file: %v", err)
	}
	defer os.Remove(tmpPath)

	modulName := "diff-coverage-gate"

	excludedPacks := []string{
		"diff-coverage-gate/pkg/mock",
		"diff-coverage-gate/internal/testutil",
	}

	excludedFiles := []string{
		"**/*_test.go",
		"**/mock_*.go",
	}

	diffParser := &diff.DiffParser{}
	coverParser := &cover.CoverParser{}

	regs := buildBenchRegexMap(excludedFiles)

	b.ResetTimer()
	startProfile(b)
	for i := 0; i < b.N; i++ {
		diffLines, err := diffParser.Parse(diffStr, excludedPacks, excludedFiles, regs)
		if err != nil {
			b.Fatalf("diff Parse error: %v", err)
		}
		if diffLines.CountAll() == 0 {
			b.Fatal("expected non-zero diff line count")
		}

		coverLines, err := coverParser.Parse(tmpPath, modulName, excludedPacks, excludedFiles, regs)
		if err != nil {
			b.Fatalf("cover Parse error: %v", err)
		}
		if coverLines.CountAll() == 0 {
			b.Fatal("expected non-zero cover line count")
		}
	}
}

func BenchmarkParserParallel(b *testing.B) {
	diffStr := `diff --git a/pkg/service/user.go b/pkg/service/user.go
index abc1234..def5678 100644
--- a/pkg/service/user.go
+++ b/pkg/service/user.go
@@ -10,3 +10,6 @@ import (
 	"fmt"
 )
 
+func GetUser(id int) (*User, error) {
+	return &User{ID: id}, nil
+}
diff --git a/pkg/repository/user_repo.go b/pkg/repository/user_repo.go
index 1112233..445566 100644
--- a/pkg/repository/user_repo.go
+++ b/pkg/repository/user_repo.go
@@ -5,3 +5,8 @@ import (
 	"context"
 )
 
+type UserRepo struct {
+	db *sql.DB
+}
+
+func NewUserRepo(db *sql.DB) *UserRepo {
+	return &UserRepo{db: db}
+}
diff --git a/internal/handler/user_handler.go b/internal/handler/user_handler.go
index aaa1111~bbb2222 100644
--- a/internal/handler/user_handler.go
+++ b/internal/handler/user_handler.go
@@ -1,3 +1,5 @@
 package handler
+
+import "net/http"
 
@@ -20,3 +22,10 @@ func (h *Handler) Handle(w http.ResponseWriter, r *http.Request) {
 		return
 	}
+
+	resp := map[string]any{
+		"user": user,
+		"ok":   true,
+	}
+	json.NewEncoder(w).Encode(resp)
+}
`

	coverData := `mode: set
diff-coverage-gate/pkg/service/user.go:10.26,12.34 1 1
diff-coverage-gate/pkg/service/user.go:13.2,15.12 2 1
diff-coverage-gate/pkg/service/user.go:16.42,16.50 1 0
diff-coverage-gate/pkg/repository/user_repo.go:5.22,8.2 1 1
diff-coverage-gate/pkg/repository/user_repo.go:10.35,12.29 1 1
diff-coverage-gate/pkg/repository/user_repo.go:13.2,13.10 1 0
diff-coverage-gate/internal/handler/user_handler.go:1.17,4.10 1 1
diff-coverage-gate/internal/handler/user_handler.go:6.58,8.16 1 1
diff-coverage-gate/internal/handler/user_handler.go:10.2,12.10 2 0
diff-coverage-gate/internal/handler/user_handler.go:14.35,16.20 1 1
`

	coverFile, err := os.CreateTemp("", "coverage-*.out")
	if err != nil {
		b.Fatalf("create temp file: %v", err)
	}
	coverFile.Close()
	tmpPath := coverFile.Name()

	if err := os.WriteFile(tmpPath, []byte(coverData), 0600); err != nil {
		b.Fatalf("write temp file: %v", err)
	}
	defer os.Remove(tmpPath)

	modulName := "diff-coverage-gate"

	excludedPacks := []string{
		"diff-coverage-gate/pkg/mock",
		"diff-coverage-gate/internal/testutil",
	}

	excludedFiles := []string{
		"**/*_test.go",
		"**/mock_*.go",
	}

	diffParser := &diff.DiffParser{}
	coverParser := &cover.CoverParser{}

	regs := buildBenchRegexMap(excludedFiles)

	b.ResetTimer()
	startProfile(b)
	for i := 0; i < b.N; i++ {
		var wg sync.WaitGroup
		wg.Add(2)

		var diffLines result.Lines
		var diffErr error

		var coverLines result.Lines
		var coverErr error

		go func() {
			defer wg.Done()
			diffLines, diffErr = diffParser.Parse(diffStr, excludedPacks, excludedFiles, regs)
		}()

		go func() {
			defer wg.Done()
			coverLines, coverErr = coverParser.Parse(tmpPath, modulName, excludedPacks, excludedFiles, regs)
		}()

		wg.Wait()

		if diffErr != nil {
			b.Fatalf("diff Parse error: %v", diffErr)
		}
		if diffLines.CountAll() == 0 {
			b.Fatal("expected non-zero diff line count")
		}

		if coverErr != nil {
			b.Fatalf("cover Parse error: %v", coverErr)
		}
		if coverLines.CountAll() == 0 {
			b.Fatal("expected non-zero cover line count")
		}
	}
}

func init() {
	log.SetOutput(io.Discard)
}

var (
	benchDirsMu sync.Mutex
	benchDirs   = make(map[string]string)
)

// getNextBenchVersionDir находит следующую свободную директорию profiles/<benchName>/v1, v2...
// Кэширует выбор на время одного запуска go test для каждого конкретного имени бенчмарка.
func getNextBenchVersionDir(baseDir, benchName string) (string, error) {
	benchDirsMu.Lock()
	defer benchDirsMu.Unlock()

	if dir, ok := benchDirs[benchName]; ok {
		return dir, nil
	}

	funcDir := filepath.Join(baseDir, benchName)
	for v := 1; ; v++ {
		candidate := filepath.Join(funcDir, fmt.Sprintf("v%d", v))
		if _, err := os.Stat(candidate); os.IsNotExist(err) {
			if err := os.MkdirAll(candidate, 0755); err != nil {
				return "", err
			}
			benchDirs[benchName] = candidate
			return candidate, nil
		}
	}
}

func startProfile(b *testing.B) {
	b.Helper()

	safeName := strings.ReplaceAll(b.Name(), "/", "_")

	dir, err := getNextBenchVersionDir("profiles", safeName)
	if err != nil {
		b.Fatalf("init profile dir: %v", err)
	}

	cpuPath := filepath.Join(dir, fmt.Sprintf("%s_cpu.prof", safeName))
	cpuFile, err := os.Create(cpuPath)
	if err != nil {
		b.Fatalf("create cpu profile: %v", err)
	}

	if err := pprof.StartCPUProfile(cpuFile); err != nil {
		cpuFile.Close()
		b.Fatalf("start cpu profile: %v", err)
	}

	b.Cleanup(func() {
		pprof.StopCPUProfile()
		cpuFile.Close()

		memPath := filepath.Join(dir, fmt.Sprintf("%s_mem.prof", safeName))
		memFile, err := os.Create(memPath)
		if err != nil {
			b.Errorf("create mem profile: %v", err)
			return
		}
		defer memFile.Close()

		runtime.GC()
		if err := pprof.WriteHeapProfile(memFile); err != nil {
			b.Errorf("write mem profile: %v", err)
		}
	})
}
