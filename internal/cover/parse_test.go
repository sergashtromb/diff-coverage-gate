package cover

import (
	"diff-coverage-gate/pkg/result"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func equalLines(a, b result.Lines) bool {
	if len(a.Ln) != len(b.Ln) {
		return false
	}
	for k, v := range a.Ln {
		ov, ok := b.Ln[k]
		if !ok {
			return false
		}
		if !slices.EqualFunc(v, ov, func(a, b result.Diap) bool {
			return a.Start == b.Start && a.End == b.End
		}) {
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
		name       string
		coverData  string
		nonExist   bool
		moduleName string
		want       result.Lines
		wantErr    bool
	}{
		{
			name: "single file with covered and uncovered blocks",
			coverData: `mode: set
file.go:10.1,12.3 1 1
file.go:15.1,16.2 1 0
file.go:20.1,22.4 2 1
`,
			want: result.Lines{
				Ln: map[string][]result.Diap{
					"file.go": {
						{Start: 10, End: 12},
						{Start: 20, End: 22},
					},
				},
			},
		},
		{
			name: "all blocks uncovered",
			coverData: `mode: set
file.go:10.1,12.3 1 0
file.go:15.1,16.2 1 0
`,
			want: result.Lines{
				Ln: map[string][]result.Diap{},
			},
		},
		{
			name: "all blocks covered",
			coverData: `mode: set
file.go:10.1,12.3 1 1
file.go:15.1,16.2 1 1
`,
			want: result.Lines{
				Ln: map[string][]result.Diap{
					"file.go": {
						{Start: 10, End: 12},
						{Start: 15, End: 16},
					},
				},
			},
		},
		{
			name: "multiple blocks in same file mixed coverage",
			coverData: `mode: set
service.go:12.45,15.2 2 1
service.go:17.56,19.16 2 1
service.go:19.16,21.3 1 0
service.go:23.2,26.18 3 1
`,
			want: result.Lines{
				Ln: map[string][]result.Diap{
					"service.go": {
						{Start: 12, End: 15},
						{Start: 17, End: 19},
						{Start: 23, End: 26},
					},
				},
			},
		},
		{
			name: "duplicate blocks merged across test runs",
			coverData: `mode: count
file.go:10.1,12.3 1 0
file.go:10.1,12.3 1 2
file.go:15.1,16.2 1 0
file.go:15.1,16.2 1 0
`,
			want: result.Lines{
				Ln: map[string][]result.Diap{
					"file.go": {
						{Start: 10, End: 12},
					},
				},
			},
		},
		{
			name: "mode: count",
			coverData: `mode: count
file.go:10.1,12.3 1 5
file.go:15.1,16.2 1 0
`,
			want: result.Lines{
				Ln: map[string][]result.Diap{
					"file.go": {
						{Start: 10, End: 12},
					},
				},
			},
		},
		{
			name: "mode: atomic (used with -race)",
			coverData: `mode: atomic
file.go:10.1,12.3 1 3
file.go:15.1,16.2 1 0
`,
			want: result.Lines{
				Ln: map[string][]result.Diap{
					"file.go": {
						{Start: 10, End: 12},
					},
				},
			},
		},
		{
			name: "header only",
			coverData: `mode: set
`,
			want: result.Lines{
				Ln: map[string][]result.Diap{},
			},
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
			want: result.Lines{
				Ln: map[string][]result.Diap{
					"internal/service/auth.go": {
						{Start: 10, End: 14},
					},
				},
			},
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
			want: result.Lines{
				Ln: map[string][]result.Diap{
					"internal/service/user.go": {
						{Start: 12, End: 15},
						{Start: 17, End: 19},
						{Start: 23, End: 26},
						{Start: 26, End: 28},
						{Start: 30, End: 30},
					},
				},
			},
		},
		{
			name:       "full import path internal/repository/postgres.go",
			moduleName: "github.com/example/app",
			coverData: `mode: set
github.com/example/app/internal/repository/postgres.go:25.60,32.2 5 1
`,
			want: result.Lines{
				Ln: map[string][]result.Diap{
					"internal/repository/postgres.go": {
						{Start: 25, End: 32},
					},
				},
			},
		},
		{
			name:       "full import path pkg/utils/hash.go",
			moduleName: "github.com/example/app",
			coverData: `mode: set
github.com/example/app/pkg/utils/hash.go:8.32,12.2 3 1
`,
			want: result.Lines{
				Ln: map[string][]result.Diap{
					"pkg/utils/hash.go": {
						{Start: 8, End: 12},
					},
				},
			},
		},
		{
			name:       "full import path mixed with short path",
			moduleName: "github.com/example/app",
			coverData: `mode: set
github.com/example/app/internal/service/auth.go:10.42,14.16 3 1
auth.go:20.1,22.3 1 1
github.com/example/app/internal/service/user.go:12.45,15.2 2 0
`,
			want: result.Lines{
				Ln: map[string][]result.Diap{
					"auth.go": {
						{Start: 20, End: 22},
					},
					"internal/service/auth.go": {
						{Start: 10, End: 14},
					},
				},
			},
		},
		{
			name:     "non-existent file returns error",
			nonExist: true,
			wantErr:  true,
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

			got, err := parser.Parse(filePath, tt.moduleName)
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
