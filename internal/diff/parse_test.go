package diff

import (
	"diff-coverage-gate/pkg/result"
	"testing"
)

type FileStatus string

const (
	StatusModified FileStatus = "M"
	StatusAdded    FileStatus = "A"
	StatusDeleted  FileStatus = "D"
	StatusRenamed  FileStatus = "R"
)

func TestParseGitDiff(t *testing.T) {
	p := DiffParser{}
	tests := map[string]struct {
		diff     string
		lines    result.Lines
		isError  bool
		retError error
	}{
		"modification of existing file": {
			diff: `diff --git a/internal/service/user.go b/internal/service/user.go
index 83db48f..f735c2d 100644
--- a/internal/service/user.go
+++ b/internal/service/user.go
@@ -12,7 +12,8 @@ func (s *UserService) GetByID(ctx context.Context, id string) (*User, error) {
 	if id == "" {
-		return nil, errors.New("empty id")
+		return nil, ErrInvalidID
 	}
+	s.logger.Debug("fetching user", "id", id)
 	return s.repo.Find(ctx, id)
 }`,
			lines: result.Lines{
				Ln: map[string][]result.Diap{
					"internal/service/user.go": {
						{Start: 13, End: 13},
						{Start: 15, End: 15},
					},
				},
			},
		},
		"creation of new file": {
			diff: `diff --git a/pkg/validator/email.go b/pkg/validator/email.go
new file mode 100644
index 0000000..4a91c12
--- /dev/null
+++ b/pkg/validator/email.go
@@ -0,0 +1,11 @@
+package validator
+
+import "strings"
+
+func IsValidEmail(email string) bool {
+	if len(email) < 5 {
+		return false
+	}
+	return strings.Contains(email, "@")
+}`,
			lines: result.Lines{
				Ln: map[string][]result.Diap{
					"pkg/validator/email.go": {{Start: 1, End: 10}},
				},
			},
		},
		"deletion of existing file": {
			diff: `diff --git a/scripts/legacy_sync.sh b/scripts/legacy_sync.sh
deleted file mode 100644
index e69de29..0000000
--- a/scripts/legacy_sync.sh
+++ /dev/null
@@ -1,3 +0,0 @@
-#!/bin/bash
-echo "Syncing..."
-exit 0`,
			lines: result.Lines{},
		},
		"file rename without content changes": {
			diff: `diff --git a/internal/old_name.go b/internal/new_name.go
similarity index 100%
rename from internal/old_name.go
rename to internal/new_name.go`,
			lines: result.Lines{},
		},
		"file rename with content changes": {
			diff: `diff --git a/internal/old_handler.go b/internal/new_handler.go
similarity index 85%
rename from internal/old_handler.go
rename to internal/new_handler.go
index 1122334..5566778 100644
--- a/internal/old_handler.go
+++ b/internal/new_handler.go
@@ -1,4 +1,5 @@
 package handler
 
+// NewHandler handles incoming requests
 func Handle() {
 }`,
			lines: result.Lines{
				Ln: map[string][]result.Diap{
					"internal/new_handler.go": {{Start: 3, End: 3}},
				},
			},
		},
		"multiple hunks in single file": {
			diff: `diff --git a/internal/config/config.go b/internal/config/config.go
index 1234567..89abcde 100644
--- a/internal/config/config.go
+++ b/internal/config/config.go
@@ -5,6 +5,8 @@ type Config struct {
 	Host string
 	Port int
+	Env  string
+	Debug bool
 }

@@ -22,5 +24,6 @@ func Load() *Config {
 	return &Config{
 		Host: "localhost",
 		Port: 8080,
+		Env:  "prod",
 	}
 }`,
			lines: result.Lines{
				Ln: map[string][]result.Diap{
					"internal/config/config.go": {
						{Start: 7, End: 8},
						{Start: 27, End: 27},
					},
				},
			},
		},
		"multiple files modified": {
			diff: `diff --git a/cmd/app/main.go b/cmd/app/main.go
index aaa1111..bbb2222 100644
--- a/cmd/app/main.go
+++ b/cmd/app/main.go
@@ -10,3 +10,4 @@ func main() {
 	app := New()
 	app.Run()
+	app.Shutdown()
 }
diff --git a/internal/app/app.go b/internal/app/app.go
index ccc3333..ddd4444 100644
--- a/internal/app/app.go
+++ b/internal/app/app.go
@@ -20,3 +20,6 @@ func (a *App) Run() {
 }
+
+func (a *App) Shutdown() {
+}`,
			lines: result.Lines{
				Ln: map[string][]result.Diap{
					"cmd/app/main.go":     {{Start: 12, End: 12}},
					"internal/app/app.go": {{Start: 21, End: 23}},
				},
			},
		},
		"single line hunk header without count": {
			diff: `diff --git a/VERSION b/VERSION
index 1111111..2222222 100644
--- a/VERSION
+++ b/VERSION
@@ -1 +1 @@
-1.0.0
+1.0.1`,
			lines: result.Lines{
				Ln: map[string][]result.Diap{
					"VERSION": {{Start: 1, End: 1}},
				},
			},
		},
		"no newline at end of file marker": {
			diff: `diff --git a/README.md b/README.md
index 3333333..4444444 100644
--- a/README.md
+++ b/README.md
@@ -1,2 +1,3 @@
 # Project
-Old description
\ No newline at end of file
+New description
+Added details
\ No newline at end of file`,
			lines: result.Lines{
				Ln: map[string][]result.Diap{
					"README.md": {{Start: 2, End: 3}},
				},
			},
		},
		"only lines deleted in existing file": {
			diff: `diff --git a/internal/utils/helper.go b/internal/utils/helper.go
index 5555555..6666666 100644
--- a/internal/utils/helper.go
+++ b/internal/utils/helper.go
@@ -10,6 +10,3 @@ func Clean(s string) string {
-	// obsolete comment
-	s = strings.TrimSpace(s)
-	// another comment
 	return s
 }`,
			lines: result.Lines{},
		},
		"binary file changed": {
			diff: `diff --git a/assets/logo.png b/assets/logo.png
index 7777777..8888888 100644
Binary files a/assets/logo.png and b/assets/logo.png differ`,
			lines: result.Lines{},
		},
		"file mode change only": {
			diff: `diff --git a/scripts/deploy.sh b/scripts/deploy.sh
old mode 100644
new mode 100755`,
			lines: result.Lines{},
		},
		"empty diff return error": {
			diff:     "",
			lines:    result.Lines{},
			isError:  true,
			retError: result.ErrInvalidArgs,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			res, err := p.Parse(tc.diff)
			if tc.isError {
				if err != tc.retError {
					t.Errorf("fail test want error %v have %v", tc.retError, err)
				}
			} else {
				if err != nil {
					t.Errorf("fail test err:%v", err)
				}
				if len(tc.lines.Ln) != len(res.Ln) {
					t.Errorf("fail test want %d files have %d", len(tc.lines.Ln), len(res.Ln))
				}
				for file, expectedDiaps := range tc.lines.Ln {
					actualDiaps, ok := res.Ln[file]
					if !ok {
						t.Errorf("fail test file %q not found in result", file)
						continue
					}
					if len(expectedDiaps) != len(actualDiaps) {
						t.Errorf("fail test file %q want %d diap have %d", file, len(expectedDiaps), len(actualDiaps))
						continue
					}
					for i, exp := range expectedDiaps {
						act := actualDiaps[i]
						if exp.Start != act.Start || exp.End != act.End {
							t.Errorf("fail test file %q diap[%d] want {%d-%d} have {%d-%d}", file, i, exp.Start, exp.End, act.Start, act.End)
						}
					}
				}
			}
		})
	}

}
