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

	p := Parser{}

	tests := map[string]struct {
		diff     string
		lines    []result.Lines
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
			lines: []result.Lines{
				{
					File:      "internal/service/user.go",
					LineStart: 15,
					LineEnd:   15,
				},
				{
					File:      "internal/service/user.go",
					LineStart: 17,
					LineEnd:   17,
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

			lines: []result.Lines{
				{
					File:      "pkg/validator/email.go",
					LineStart: 1,
					LineEnd:   10,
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
			lines: []result.Lines{},
		},

		"file rename without content changes": {
			diff: `diff --git a/internal/old_name.go b/internal/new_name.go
similarity index 100%
rename from internal/old_name.go
rename to internal/new_name.go`,
			lines: []result.Lines{},
		},

		"empty diff return error": {
			diff:     "",
			lines:    []result.Lines{},
			isError:  true,
			retError: result.ErrInvalidArgs,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {

			countElem := len(tc.lines)
			res, err := p.Parse(tc.diff)
			if tc.isError {

				if err != tc.retError {
					t.Errorf("fail test want error %v have %v", tc.retError, err)
				}
			} else {
				if err != nil {
					t.Errorf("fail test err:%v", err)
				}

				if countElem != len(res) {
					t.Errorf("fail test want elems %v have %v", countElem, len(res))
				}

				for _, elem := range tc.lines {

					find := false
					for _, inElem := range res {
						if elem.File == inElem.File && elem.LineStart == inElem.LineStart && elem.LineEnd == inElem.LineEnd {
							find = true
							break
						}
					}

					if !find {
						t.Error("fail test arrays dont equal")
					}
				}
			}

		})
	}
}
