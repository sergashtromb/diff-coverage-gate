package cover

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"diff-coverage-gate/pkg/result"
)

func buildRegexMap(patterns []string) map[string]*regexp.Regexp {
	regs := make(map[string]*regexp.Regexp)
	for _, p := range patterns {
		regs[p] = regexp.MustCompile(result.ConvertPattern(p))
	}
	return regs
}

func equalLines(a, b result.Lines) bool {
	var aEntries, bEntries []struct {
		file   string
		line   int
		status result.Status
	}

	a.ForEach(func(f string, l int, s result.Status) {
		aEntries = append(aEntries, struct {
			file   string
			line   int
			status result.Status
		}{f, l, s})
	})
	b.ForEach(func(f string, l int, s result.Status) {
		bEntries = append(bEntries, struct {
			file   string
			line   int
			status result.Status
		}{f, l, s})
	})

	if len(aEntries) != len(bEntries) {
		return false
	}

	for _, aE := range aEntries {
		s, ok := b.Get(aE.file, aE.line)
		if !ok || s != aE.status {
			return false
		}
	}
	return true
}

func TestCoverParser_Parse(t *testing.T) {
	tmpDir := t.TempDir()

	makeCoverFile := func(t *testing.T, content string) string {
		t.Helper()
		f, err := os.CreateTemp(tmpDir, "cover-*.out")
		if err != nil {
			t.Fatalf("failed to create temp cover file: %v", err)
		}
		defer f.Close()

		if _, err := f.WriteString(content); err != nil {
			t.Fatalf("failed to write cover data: %v", err)
		}
		return f.Name()
	}

	tests := []struct {
		name          string
		coverData     string
		nonExist      bool
		moduleName    string
		excludePkgs   []string
		excludeFiles  []string
		want          result.Lines
		wantErr       bool
	}{
		{
			name: "single file with covered and uncovered blocks",
			coverData: `mode: set
file.go:10.1,12.3 1 1
file.go:15.1,16.2 1 0
file.go:20.1,22.4 2 1
`,
			want: func() result.Lines {
				l := result.NewLines()
				for i := 10; i <= 12; i++ {
					l.Add("file.go", i, result.Covered)
				}
				for i := 15; i <= 16; i++ {
					l.Add("file.go", i, result.Uncovered)
				}
				for i := 20; i <= 22; i++ {
					l.Add("file.go", i, result.Covered)
				}
				return l
			}(),
		},
		{
			name: "all blocks uncovered",
			coverData: `mode: set
file.go:10.1,12.3 1 0
file.go:15.1,16.2 1 0
`,
			want: func() result.Lines {
				l := result.NewLines()
				for i := 10; i <= 12; i++ {
					l.Add("file.go", i, result.Uncovered)
				}
				for i := 15; i <= 16; i++ {
					l.Add("file.go", i, result.Uncovered)
				}
				return l
			}(),
		},
		{
			name: "all blocks covered",
			coverData: `mode: set
file.go:10.1,12.3 1 1
file.go:15.1,16.2 1 1
`,
			want: func() result.Lines {
				l := result.NewLines()
				for i := 10; i <= 12; i++ {
					l.Add("file.go", i, result.Covered)
				}
				for i := 15; i <= 16; i++ {
					l.Add("file.go", i, result.Covered)
				}
				return l
			}(),
		},
		{
			name: "multiple blocks in same file mixed coverage",
			coverData: `mode: set
service.go:12.45,15.2 2 1
service.go:17.56,19.16 2 1
service.go:19.16,21.3 1 0
service.go:23.2,26.18 3 1
`,
			want: func() result.Lines {
				l := result.NewLines()
				for i := 12; i <= 15; i++ {
					l.Add("service.go", i, result.Covered)
				}
				for i := 17; i <= 18; i++ {
					l.Add("service.go", i, result.Covered)
				}
				for i := 19; i <= 21; i++ {
					l.Add("service.go", i, result.Uncovered)
				}
				for i := 23; i <= 26; i++ {
					l.Add("service.go", i, result.Covered)
				}
				return l
			}(),
		},
		{
			name: "duplicate blocks merged across test runs",
			coverData: `mode: count
file.go:10.1,12.3 1 0
file.go:10.1,12.3 1 2
file.go:15.1,16.2 1 0
file.go:15.1,16.2 1 0
`,
			want: func() result.Lines {
				l := result.NewLines()
				for i := 10; i <= 12; i++ {
					l.Add("file.go", i, result.Covered)
				}
				for i := 15; i <= 16; i++ {
					l.Add("file.go", i, result.Uncovered)
				}
				return l
			}(),
		},
		{
			name: "mode: count",
			coverData: `mode: count
file.go:10.1,12.3 1 5
file.go:15.1,16.2 1 0
`,
			want: func() result.Lines {
				l := result.NewLines()
				for i := 10; i <= 12; i++ {
					l.Add("file.go", i, result.Covered)
				}
				for i := 15; i <= 16; i++ {
					l.Add("file.go", i, result.Uncovered)
				}
				return l
			}(),
		},
		{
			name: "mode: atomic (used with -race)",
			coverData: `mode: atomic
file.go:10.1,12.3 1 3
file.go:15.1,16.2 1 0
`,
			want: func() result.Lines {
				l := result.NewLines()
				for i := 10; i <= 12; i++ {
					l.Add("file.go", i, result.Covered)
				}
				for i := 15; i <= 16; i++ {
					l.Add("file.go", i, result.Uncovered)
				}
				return l
			}(),
		},
		{
			name: "header only",
			coverData: `mode: set
`,
			want: result.Lines{},
		},
		{
			name:      "completely empty file",
			coverData: "",
			wantErr:   true,
		},
		{
			name:      "invalid mode header",
			coverData: "invalid header\nfile.go:10.1,12.3 1 1\n",
			wantErr:   true,
		},
		{
			name: "malformed block line",
			coverData: `mode: set
file.go:bad_line_format 1 1
`,
			wantErr: true,
		},
		{
			name:       "full import path internal/service/auth.go",
			moduleName: "github.com/example/app",
			coverData: `mode: set
github.com/example/app/internal/service/auth.go:10.42,14.16 3 1
github.com/example/app/internal/service/auth.go:14.16,16.3 1 0
github.com/example/app/internal/service/auth.go:18.2,22.2 3 0
`,
			want: func() result.Lines {
				l := result.NewLines()
				for i := 10; i <= 13; i++ {
					l.Add("internal/service/auth.go", i, result.Covered)
				}
				for i := 14; i <= 16; i++ {
					l.Add("internal/service/auth.go", i, result.Uncovered)
				}
				for i := 18; i <= 22; i++ {
					l.Add("internal/service/auth.go", i, result.Uncovered)
				}
				return l
			}(),
		},
		{
			name:       "full import path internal/service/user.go",
			moduleName: "github.com/example/app",
			coverData: `mode: set
github.com/example/app/internal/service/user.go:12.45,15.2 2 1
github.com/example/app/internal/service/user.go:17.56,19.16 2 1
github.com/example/app/internal/service/user.go:19.16,21.3 1 0
github.com/example/app/internal/service/user.go:23.2,26.18 3 1
github.com/example/app/internal/service/user.go:26.18,28.3 1 1
github.com/example/app/internal/service/user.go:30.2,30.14 1 1
`,
			want: func() result.Lines {
				l := result.NewLines()
				for i := 12; i <= 15; i++ {
					l.Add("internal/service/user.go", i, result.Covered)
				}
				for i := 17; i <= 18; i++ {
					l.Add("internal/service/user.go", i, result.Covered)
				}
				for i := 19; i <= 21; i++ {
					l.Add("internal/service/user.go", i, result.Uncovered)
				}
				for i := 23; i <= 28; i++ {
					l.Add("internal/service/user.go", i, result.Covered)
				}
				for i := 30; i <= 30; i++ {
					l.Add("internal/service/user.go", i, result.Covered)
				}
				return l
			}(),
		},
		{
			name:       "full import path internal/repository/postgres.go",
			moduleName: "github.com/example/app",
			coverData: `mode: set
github.com/example/app/internal/repository/postgres.go:25.60,32.2 5 1
`,
			want: func() result.Lines {
				l := result.NewLines()
				for i := 25; i <= 32; i++ {
					l.Add("internal/repository/postgres.go", i, result.Covered)
				}
				return l
			}(),
		},
		{
			name:       "full import path pkg/utils/hash.go",
			moduleName: "github.com/example/app",
			coverData: `mode: set
github.com/example/app/pkg/utils/hash.go:8.32,12.2 3 1
`,
			want: func() result.Lines {
				l := result.NewLines()
				for i := 8; i <= 12; i++ {
					l.Add("pkg/utils/hash.go", i, result.Covered)
				}
				return l
			}(),
		},
		{
			name:       "full import path mixed with short path",
			moduleName: "github.com/example/app",
			coverData: `mode: set
github.com/example/app/internal/service/auth.go:10.42,14.16 3 1
auth.go:20.1,22.3 1 1
github.com/example/app/internal/service/user.go:12.45,15.2 2 0
`,
			want: func() result.Lines {
				l := result.NewLines()
				for i := 10; i <= 14; i++ {
					l.Add("internal/service/auth.go", i, result.Covered)
				}
				for i := 20; i <= 22; i++ {
					l.Add("auth.go", i, result.Covered)
				}
				for i := 12; i <= 15; i++ {
					l.Add("internal/service/user.go", i, result.Uncovered)
				}
				return l
			}(),
		},
		{
			name:     "non-existent file returns error",
			nonExist: true,
			wantErr:  true,
		},
		{
			name: "excluded package skipped",
			coverData: `mode: set
github.com/example/app/internal/mocks/user_service.go:10.1,12.3 1 1
github.com/example/app/internal/mocks/user_service.go:15.1,16.2 1 0
`,
			moduleName:  "github.com/example/app",
			excludePkgs: []string{"mocks"},
			want:        result.Lines{},
		},
		{
			name: "excluded package with full path",
			coverData: `mode: set
github.com/example/app/pkg/validator/email.go:8.32,12.2 3 1
github.com/example/app/pkg/validator/email.go:14.1,15.3 1 0
`,
			moduleName:   "github.com/example/app",
			excludePkgs:  []string{"pkg/validator"},
			want:         result.Lines{},
		},
		{
			name: "file excluded by glob pattern",
			coverData: `mode: set
github.com/example/app/internal/service/user.go:10.42,14.16 3 1
github.com/example/app/internal/service/user.go:14.16,16.3 1 0
`,
			moduleName:   "github.com/example/app",
			excludeFiles: []string{"**/user.go"},
			want:         result.Lines{},
		},
		{
			name: "file excluded by exact glob",
			coverData: `mode: set
github.com/example/app/cmd/app/main.go:10.1,12.3 1 1
github.com/example/app/cmd/app/main.go:15.1,16.2 1 0
`,
			moduleName:   "github.com/example/app",
			excludeFiles: []string{"cmd/app/main.go"},
			want:         result.Lines{},
		},
		{
			name: "multiple exclusions package and glob",
			coverData: `mode: set
github.com/example/app/internal/mocks/user_service.go:10.1,12.3 1 1
github.com/example/app/internal/service/auth.go:10.42,14.16 3 1
github.com/example/app/internal/service/auth.go:14.16,16.3 1 0
github.com/example/app/internal/service/user.go:12.45,15.2 2 1
`,
			moduleName:   "github.com/example/app",
			excludePkgs:  []string{"mocks"},
			excludeFiles: []string{"**/user.go"},
			want: func() result.Lines {
				l := result.NewLines()
				for i := 10; i <= 14; i++ {
					l.Add("internal/service/auth.go", i, result.Covered)
				}
				for i := 14; i <= 16; i++ {
					l.Add("internal/service/auth.go", i, result.Uncovered)
				}
				return l
			}(),
		},
		{
			name: "no exclusion empty arrays",
			coverData: `mode: set
github.com/example/app/internal/service/user.go:12.45,15.2 2 1
github.com/example/app/internal/service/user.go:17.56,19.16 2 0
`,
			moduleName:   "github.com/example/app",
			excludePkgs:  []string{},
			excludeFiles: []string{},
			want: func() result.Lines {
				l := result.NewLines()
				for i := 12; i <= 15; i++ {
					l.Add("internal/service/user.go", i, result.Covered)
				}
				for i := 17; i <= 19; i++ {
					l.Add("internal/service/user.go", i, result.Uncovered)
				}
				return l
			}(),
		},
		{
			name: "glob does not match file",
			coverData: `mode: set
github.com/example/app/internal/service/user.go:10.42,14.16 3 1
github.com/example/app/internal/service/user.go:14.16,16.3 1 0
`,
			moduleName:   "github.com/example/app",
			excludeFiles: []string{"**/handler.go"},
			want: func() result.Lines {
				l := result.NewLines()
				for i := 10; i <= 14; i++ {
					l.Add("internal/service/user.go", i, result.Covered)
				}
				for i := 14; i <= 16; i++ {
					l.Add("internal/service/user.go", i, result.Uncovered)
				}
				return l
			}(),
		},
	}

	parser := &CoverParser{}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var filePath string
			if tt.nonExist {
				filePath = filepath.Join(tmpDir, "nonexistent.cover")
			} else {
				filePath = makeCoverFile(t, tt.coverData)
			}

			regs := buildRegexMap(tt.excludeFiles)
			got, err := parser.Parse(filePath, tt.moduleName, tt.excludePkgs, tt.excludeFiles, regs)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Parse() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}

			if !equalLines(got, tt.want) {
				t.Errorf("Parse() mismatch:\ngot:  %+v\nwant: %+v", got, tt.want)
			}
		})
	}
}
