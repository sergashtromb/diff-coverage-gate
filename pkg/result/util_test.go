package result

import (
	"regexp"
	"testing"
)

func TestHasInGlobArray(t *testing.T) {
	tests := []struct {
		name    string
		main    string
		arr     []string
		want    bool
		wantErr bool
	}{
		{
			name:    "empty array",
			main:    "pkg/main.go",
			arr:     []string{},
			want:    false,
			wantErr: false,
		},
		{
			name:    "nil array",
			main:    "pkg/main.go",
			arr:     nil,
			want:    false,
			wantErr: false,
		},
		{
			name:    "empty main string",
			main:    "",
			arr:     []string{"*.go"},
			want:    false,
			wantErr: false,
		},
		// Single star: matches any single path segment component
		{
			name:    "single star matches filename",
			main:    "pkg/main.go",
			arr:     []string{"pkg/*.go"},
			want:    true,
			wantErr: false,
		},
		{
			name:    "single star does not cross directory",
			main:    "pkg/sub/main.go",
			arr:     []string{"pkg/*.go"},
			want:    false,
			wantErr: false,
		},
		{
			name:    "single star no match",
			main:    "pkg/main.go",
			arr:     []string{"pkg/*.txt"},
			want:    false,
			wantErr: false,
		},
		// Question mark: matches any single character except /
		{
			name:    "question mark matches single char",
			main:    "pkg/main.go",
			arr:     []string{"pkg/mai?.go"},
			want:    true,
			wantErr: false,
		},
		{
			name:    "question mark does not match slash",
			main:    "pkg/a/b.go",
			arr:     []string{"pkg/?.b.go"},
			want:    false,
			wantErr: false,
		},
		{
			name:    "question mark no match",
			main:    "pkg/main.go",
			arr:     []string{"pkg/maiX.go"},
			want:    false,
			wantErr: false,
		},
		// Double star: matches any number of path segments
		{
			name:    "double star matches everything",
			main:    "pkg/main.go",
			arr:     []string{"**/*.go"},
			want:    true,
			wantErr: false,
		},
		{
			name:    "double star matches nested path",
			main:    "pkg/sub/deep/main.go",
			arr:     []string{"**/*.go"},
			want:    true,
			wantErr: false,
		},
		{
			name:    "double star matches at root",
			main:    "main.go",
			arr:     []string{"**/*.go"},
			want:    true,
			wantErr: false,
		},
		{
			name:    "double star with prefix",
			main:    "internal/pkg/main.go",
			arr:     []string{"internal/**"},
			want:    true,
			wantErr: false,
		},
		{
			name:    "double star with prefix no match",
			main:    "external/pkg/main.go",
			arr:     []string{"internal/**"},
			want:    false,
			wantErr: false,
		},
		// Basename fallback for ** patterns
		{
			name:    "double star basename fallback matches",
			main:    "some/deep/path/main.go",
			arr:     []string{"**/main.go"},
			want:    true,
			wantErr: false,
		},
		{
			name:    "double star basename fallback no match",
			main:    "some/deep/path/util.go",
			arr:     []string{"**/main.go"},
			want:    false,
			wantErr: false,
		},
		// Multiple patterns
		{
			name:    "multiple patterns first matches",
			main:    "pkg/main.go",
			arr:     []string{"pkg/*.go", "other/*.go"},
			want:    true,
			wantErr: false,
		},
		{
			name:    "multiple patterns second matches",
			main:    "other/util.go",
			arr:     []string{"pkg/*.go", "other/*.go"},
			want:    true,
			wantErr: false,
		},
		{
			name:    "multiple patterns none match",
			main:    "pkg/main.go",
			arr:     []string{"vendor/*.go", "thirdparty/*.go"},
			want:    false,
			wantErr: false,
		},
		// Exact match (no wildcards)
		{
			name:    "exact match",
			main:    "pkg/main.go",
			arr:     []string{"pkg/main.go"},
			want:    true,
			wantErr: false,
		},
		{
			name:    "exact no match",
			main:    "pkg/main.go",
			arr:     []string{"pkg/util.go"},
			want:    false,
			wantErr: false,
		},
		// Escaped special characters
		{
			name:    "literal dot in pattern",
			main:    "pkg/main.go",
			arr:     []string{"pkg/main.go"},
			want:    true,
			wantErr: false,
		},
		{
			name:    "literal dot no match",
			main:    "pkg/mainXgo",
			arr:     []string{"pkg/main.go"},
			want:    false,
			wantErr: false,
		},
		// Complex patterns
		{
			name:    "star in middle of pattern",
			main:    "pkg/test_main.go",
			arr:     []string{"pkg/test_*.go"},
			want:    true,
			wantErr: false,
		},
		{
			name:    "star at start",
			main:    "pkg/main.go",
			arr:     []string{"*/*.go"},
			want:    true,
			wantErr: false,
		},
		{
			name:    "star at end",
			main:    "pkg/main",
			arr:     []string{"pkg/main*"},
			want:    true,
			wantErr: false,
		},
		// Multiple stars
		{
			name:    "multiple single stars",
			main:    "a/b/c.go",
			arr:     []string{"a/*.c.go"},
			want:    false,
			wantErr: false,
		},
		{
			name:    "multiple single stars matches",
			main:    "a/b.go",
			arr:     []string{"a/*.go"},
			want:    true,
			wantErr: false,
		},
		// Edge cases with special regex characters
		{
			name:    "parentheses in filename literal",
			main:    "pkg/test(v1).go",
			arr:     []string{"pkg/test(v1).go"},
			want:    true,
			wantErr: false,
		},
		{
			name:    "brackets in filename literal",
			main:    "pkg/test[v1].go",
			arr:     []string{"pkg/test[v1].go"},
			want:    true,
			wantErr: false,
		},
		{
			name:    "plus in filename literal",
			main:    "pkg/test+v1.go",
			arr:     []string{"pkg/test+v1.go"},
			want:    true,
			wantErr: false,
		},
		{
			name:    "pipe in filename literal",
			main:    "pkg/test|v1.go",
			arr:     []string{"pkg/test|v1.go"},
			want:    true,
			wantErr: false,
		},
		// Full path with slashes
		{
			name:    "full path single star",
			main:    "/home/user/project/pkg/main.go",
			arr:     []string{"/home/user/project/pkg/*.go"},
			want:    true,
			wantErr: false,
		},
		{
			name:    "full path double star",
			main:    "/home/user/project/pkg/sub/main.go",
			arr:     []string{"/home/user/project/**"},
			want:    true,
			wantErr: false,
		},
		// Case sensitivity
		{
			name:    "case sensitive no match",
			main:    "pkg/Main.go",
			arr:     []string{"pkg/main.go"},
			want:    false,
			wantErr: false,
		},
		{
			name:    "case sensitive match",
			main:    "pkg/Main.go",
			arr:     []string{"pkg/Main.go"},
			want:    true,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := HasInGlobArray(tt.main, tt.arr)
			if tt.wantErr {
				if err == nil {
					t.Errorf("HasInGlobArray(%q, %v) expected error, got nil", tt.main, tt.arr)
				}
				return
			}
			if err != nil {
				t.Errorf("HasInGlobArray(%q, %v) unexpected error: %v", tt.main, tt.arr, err)
				return
			}
			if got != tt.want {
				t.Errorf("HasInGlobArray(%q, %v) = %v, want %v", tt.main, tt.arr, got, tt.want)
			}
		})
	}
}

func TestHasInArray(t *testing.T) {
	tests := []struct {
		name   string
		main   string
		arr    []string
		expect bool
	}{
		{
			name:   "exact match in array",
			main:   "pkg/main.go",
			arr:    []string{"pkg/main.go", "pkg/util.go"},
			expect: true,
		},
		{
			name:   "substring match in array",
			main:   "pkg/main.go",
			arr:    []string{"pkg/main", "pkg/util"},
			expect: true,
		},
		{
			name:   "no match",
			main:   "pkg/main.go",
			arr:    []string{"pkg/util.go", "pkg/helper.go"},
			expect: false,
		},
		{
			name:   "empty array",
			main:   "pkg/main.go",
			arr:    []string{},
			expect: false,
		},
		{
			name:   "nil array",
			main:   "pkg/main.go",
			arr:    nil,
			expect: false,
		},
		{
			name:   "empty main string with non-empty array",
			main:   "",
			arr:    []string{"test"},
			expect: false,
		},
		{
			name:   "empty main string with empty array",
			main:   "",
			arr:    []string{},
			expect: false,
		},
		{
			name:   "empty main string with empty element in array",
			main:   "",
			arr:    []string{""},
			expect: true,
		},
		{
			name:   "empty string in array matches anything",
			main:   "pkg/main.go",
			arr:    []string{""},
			expect: true,
		},
		{
			name:   "single element array match",
			main:   "test.go",
			arr:    []string{"test.go"},
			expect: true,
		},
		{
			name:   "single element array no match",
			main:   "test.go",
			arr:    []string{"other.go"},
			expect: false,
		},
		{
			name:   "partial path match",
			main:   "internal/pkg/main.go",
			arr:    []string{"pkg/main"},
			expect: true,
		},
		{
			name:   "case sensitive match",
			main:   "pkg/Main.go",
			arr:    []string{"pkg/main.go"},
			expect: false,
		},
		{
			name:   "case sensitive match found",
			main:   "pkg/Main.go",
			arr:    []string{"pkg/Main"},
			expect: true,
		},
		{
			name:   "multiple elements first matches",
			main:   "pkg/main.go",
			arr:    []string{"pkg/main.go", "pkg/util.go", "pkg/helper.go"},
			expect: true,
		},
		{
			name:   "multiple elements last matches",
			main:   "pkg/main.go",
			arr:    []string{"pkg/util.go", "pkg/helper.go", "pkg/main.go"},
			expect: true,
		},
		{
			name:   "multiple elements middle matches",
			main:   "pkg/main.go",
			arr:    []string{"pkg/util.go", "pkg/main", "pkg/helper.go"},
			expect: true,
		},
		{
			name:   "special characters in path",
			main:   "pkg/test-file_v1.2.go",
			arr:    []string{"test-file"},
			expect: true,
		},
		{
			name:   "full path contains element",
			main:   "/home/user/project/pkg/main.go",
			arr:    []string{"project/pkg"},
			expect: true,
		},
		{
			name:   "element longer than main",
			main:   "a",
			arr:    []string{"ab"},
			expect: false,
		},
		{
			name:   "main longer than element",
			main:   "abcdefgh",
			arr:    []string{"bcde"},
			expect: true,
		},
		{
			name:   "duplicate elements in array",
			main:   "pkg/main.go",
			arr:    []string{"pkg/main.go", "pkg/main.go", "pkg/main.go"},
			expect: true,
		},
		{
			name:   "whitespace in path",
			main:   "pkg/my file.go",
			arr:    []string{"my file"},
			expect: true,
		},
		{
			name:   "whitespace in main but not in array",
			main:   "pkg/my file.go",
			arr:    []string{"myfile"},
			expect: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := HasInArray(tt.main, tt.arr)
			if got != tt.expect {
				t.Errorf("HasInArray(%q, %v) = %v, want %v",
					tt.main, tt.arr, got, tt.expect)
			}
		})
	}
}
func TestConvertPattern(t *testing.T) {
	tests := []struct {
		name    string
		pattern string
		expect  string
	}{
		{
			name:    "empty pattern",
			pattern: "",
			expect:  "^$",
		},
		{
			name:    "literal string",
			pattern: "main.go",
			expect:  "^main\\.go$",
		},
		{
			name:    "single star",
			pattern: "*.go",
			expect:  "^[^/]*\\.go$",
		},
		{
			name:    "single star in middle",
			pattern: "pkg/*.go",
			expect:  "^pkg/[^/]*\\.go$",
		},
		{
			name:    "single star at end",
			pattern: "pkg/",
			expect:  "^pkg/$",
		},
		{
			name:    "double star",
			pattern: "**/*.go",
			expect:  "^.*/[^/]*\\.go$",
		},
		{
			name:    "double star at start",
			pattern: "**/main.go",
			expect:  "^.*/main\\.go$",
		},
		{
			name:    "double star in middle",
			pattern: "pkg/**/test.go",
			expect:  "^pkg/.*/test\\.go$",
		},
		{
			name:    "double star at end",
			pattern: "pkg/**",
			expect:  "^pkg/.*$",
		},
		{
			name:    "question mark",
			pattern: "?.go",
			expect:  "^[^/]\\.go$",
		},
		{
			name:    "question mark in middle",
			pattern: "pkg/?.go",
			expect:  "^pkg/[^/]\\.go$",
		},
		{
			name:    "mixed single star and double star",
			pattern: "**/*.go",
			expect:  "^.*/[^/]*\\.go$",
		},
		{
			name:    "multiple single stars",
			pattern: "*.txt",
			expect:  "^[^/]*\\.txt$",
		},
		{
			name:    "multiple question marks",
			pattern: "???.go",
			expect:  "^[^/][^/][^/]\\.go$",
		},
		{
			name:    "escaped dot",
			pattern: "file.txt",
			expect:  "^file\\.txt$",
		},
		{
			name:    "escaped brackets",
			pattern: "file[1].go",
			expect:  "^file\\[1\\]\\.go$",
		},
		{
			name:    "escaped parentheses",
			pattern: "file(1).go",
			expect:  "^file\\(1\\)\\.go$",
		},
		{
			name:    "escaped braces",
			pattern: "file{1}.go",
			expect:  "^file\\{1\\}\\.go$",
		},
		{
			name:    "escaped plus",
			pattern: "file+go",
			expect:  "^file\\+go$",
		},
		{
			name:    "escaped pipe",
			pattern: "file|go",
			expect:  "^file\\|go$",
		},
		{
			name:    "escaped caret",
			pattern: "file^go",
			expect:  "^file\\^go$",
		},
		{
			name:    "escaped dollar",
			pattern: "file$go",
			expect:  "^file\\$go$",
		},
		{
			name:    "escaped backslash",
			pattern: "file\\go",
			expect:  "^file\\\\go$",
		},
		{
			name:    "complex pattern",
			pattern: "pkg/**/*.go",
			expect:  "^pkg/.*/[^/]*\\.go$",
		},
		{
			name:    "pattern with numbers",
			pattern: "file123.txt",
			expect:  "^file123\\.txt$",
		},
		{
			name:    "pattern with underscores and dashes",
			pattern: "my_file-name_test.go",
			expect:  "^my_file-name_test\\.go$",
		},
		{
			name:    "single question mark only",
			pattern: "?",
			expect:  "^[^/]$",
		},
		{
			name:    "single star only",
			pattern: "*",
			expect:  "^[^/]*$",
		},
		{
			name:    "double star only",
			pattern: "**",
			expect:  "^.*$",
		},
		{
			name:    "path with slashes",
			pattern: "a/b/c.go",
			expect:  "^a/b/c\\.go$",
		},
		{
			name:    "single star with slash after",
			pattern: "a/*/c.go",
			expect:  "^a/[^/]*/c\\.go$",
		},
		{
			name:    "multiple special chars",
			pattern: "a.b[c](d){e}f+g|h^i$j\\k",
			expect:  "^a\\.b\\[c\\]\\(d\\)\\{e\\}f\\+g\\|h\\^i\\$j\\\\k$",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ConvertPattern(tt.pattern)
			if got != tt.expect {
				t.Errorf("ConvertPattern(%q) = %q, want %q",
					tt.pattern, got, tt.expect)
			}
		})
	}
}

func TestConvertPattern_RegexValidity(t *testing.T) {
	tests := []struct {
		name      string
		pattern   string
		matches   []string
		noMatches []string
	}{
		{
			name:      "*.go matches single segment",
			pattern:   "*.go",
			matches:   []string{"main.go", "test.go", "a.go"},
			noMatches: []string{"pkg/main.go", "main.go.bak"},
		},
		{
			name:      "**/*.go matches any depth with slash",
			pattern:   "**/*.go",
			matches:   []string{"pkg/main.go", "pkg/sub/main.go"},
			noMatches: []string{"main.go", "main.txt", "pkg/main.go.bak"},
		},
		{
			name:      "pkg/*.go matches one level",
			pattern:   "pkg/*.go",
			matches:   []string{"pkg/main.go", "pkg/test.go"},
			noMatches: []string{"main.go", "pkg/sub/main.go"},
		},
		{
			name:      "? matches single char",
			pattern:   "?.go",
			matches:   []string{"a.go", "x.go"},
			noMatches: []string{"ab.go", "go", "a.txt"},
		},
		{
			name:      "literal matches exact",
			pattern:   "main.go",
			matches:   []string{"main.go"},
			noMatches: []string{"main.txt", "main", "xmain.go"},
		},
		{
			name:      "**/main.go matches with slash",
			pattern:   "**/main.go",
			matches:   []string{"pkg/main.go", "a/b/c/main.go"},
			noMatches: []string{"main.go", "main.txt", "xmain.go"},
		},
		{
			name:      "escaped dot",
			pattern:   "file.txt",
			matches:   []string{"file.txt"},
			noMatches: []string{"fileXtxt", "file.txt.bak"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			re := ConvertPattern(tt.pattern)

			for _, s := range tt.matches {
				if !match(re, s) {
					t.Errorf("ConvertPattern(%q) = %q should match %q",
						tt.pattern, re, s)
				}
			}

			for _, s := range tt.noMatches {
				if match(re, s) {
					t.Errorf("ConvertPattern(%q) = %q should NOT match %q",
						tt.pattern, re, s)
				}
			}
		})
	}
}

func match(re, s string) bool {
	m, _ := regexp.MatchString(re, s)
	return m
}

func TestHasInRegex(t *testing.T) {
	tests := []struct {
		name    string
		main    string
		arr     []string
		regex   map[string]*regexp.Regexp
		want    bool
		wantErr bool
	}{
		{
			name:    "empty array",
			main:    "pkg/main.go",
			arr:     []string{},
			regex:   map[string]*regexp.Regexp{},
			want:    false,
			wantErr: false,
		},
		{
			name:    "nil array",
			main:    "pkg/main.go",
			arr:     nil,
			regex:   map[string]*regexp.Regexp{},
			want:    false,
			wantErr: false,
		},
		{
			name:    "nil regex map",
			main:    "pkg/main.go",
			arr:     []string{"pkg/main.go"},
			regex:   nil,
			want:    false,
			wantErr: false,
		},
		{
			name:    "nil array and nil regex",
			main:    "pkg/main.go",
			arr:     nil,
			regex:   nil,
			want:    false,
			wantErr: false,
		},
		{
			name:    "empty regex map",
			main:    "pkg/main.go",
			arr:     []string{"pkg/main.go"},
			regex:   map[string]*regexp.Regexp{},
			want:    false,
			wantErr: false,
		},
		{
			name:    "regex match",
			main:    "pkg/main.go",
			arr:     []string{"pkg/main.go"},
			regex:   map[string]*regexp.Regexp{"pkg/main.go": regexp.MustCompile("^pkg/main\\.go$")},
			want:    true,
			wantErr: false,
		},
		{
			name:    "regex no match",
			main:    "pkg/main.go",
			arr:     []string{"pkg/main.go"},
			regex:   map[string]*regexp.Regexp{"pkg/main.go": regexp.MustCompile("^pkg/util\\.go$")},
			want:    false,
			wantErr: false,
		},
		{
			name:    "regex nil entry",
			main:    "pkg/main.go",
			arr:     []string{"pkg/main.go"},
			regex:   map[string]*regexp.Regexp{"pkg/main.go": nil},
			want:    false,
			wantErr: false,
		},
		{
			name:    "regex with wildcard pattern",
			main:    "pkg/test_main.go",
			arr:     []string{"pkg/test_.*\\.go"},
			regex:   map[string]*regexp.Regexp{"pkg/test_.*\\.go": regexp.MustCompile("^pkg/test_.*\\.go$")},
			want:    true,
			wantErr: false,
		},
		{
			name:    "multiple patterns first matches via regex",
			main:    "pkg/main.go",
			arr:     []string{"pkg/main.go", "pkg/util.go"},
			regex:   map[string]*regexp.Regexp{"pkg/main.go": regexp.MustCompile("^pkg/main\\.go$")},
			want:    true,
			wantErr: false,
		},
		{
			name:    "multiple patterns second matches via regex",
			main:    "pkg/util.go",
			arr:     []string{"pkg/main.go", "pkg/util.go"},
			regex:   map[string]*regexp.Regexp{"pkg/util.go": regexp.MustCompile("^pkg/util\\.go$")},
			want:    true,
			wantErr: false,
		},
		{
			name:    "multiple patterns none match",
			main:    "pkg/main.go",
			arr:     []string{"pkg/util.go", "vendor/*.go"},
			regex:   map[string]*regexp.Regexp{"pkg/util.go": regexp.MustCompile("^pkg/util\\.go$")},
			want:    false,
			wantErr: false,
		},
		// Basename fallback for ** patterns
		{
			name:    "double star basename fallback matches",
			main:    "some/deep/path/main.go",
			arr:     []string{"**/main.go"},
			regex:   map[string]*regexp.Regexp{"main.go": regexp.MustCompile(`^main\.go$`)},
			want:    true,
			wantErr: false,
		},
		{
			name:    "double star basename fallback no match",
			main:    "some/deep/path/util.go",
			arr:     []string{"**/main.go"},
			regex:   map[string]*regexp.Regexp{"main.go": regexp.MustCompile(`^main\.go$`)},
			want:    false,
			wantErr: false,
		},
		// Regex match takes priority over basename fallback
		{
			name:    "regex match before basename fallback",
			main:    "main.go",
			arr:     []string{"**/main.go"},
			regex:   map[string]*regexp.Regexp{"**/main.go": regexp.MustCompile("^main\\.go$")},
			want:    true,
			wantErr: false,
		},
		// Regex match with complex patterns
		{
			name:    "regex with character class",
			main:    "pkg/test1.go",
			arr:     []string{"pkg/test[0-9]+\\.go"},
			regex:   map[string]*regexp.Regexp{"pkg/test[0-9]+\\.go": regexp.MustCompile(`^pkg/test[0-9]+\.go$`)},
			want:    true,
			wantErr: false,
		},
		{
			name:    "regex with optional group",
			main:    "pkg/test.go",
			arr:     []string{"pkg/test(-backup)?\\.go"},
			regex:   map[string]*regexp.Regexp{"pkg/test(-backup)?\\.go": regexp.MustCompile(`^pkg/test(-backup)?\.go$`)},
			want:    true,
			wantErr: false,
		},
		{
			name:    "regex with anchor no match",
			main:    "xpkg/main.go",
			arr:     []string{"^pkg/main\\.go$"},
			regex:   map[string]*regexp.Regexp{"^pkg/main\\.go$": regexp.MustCompile(`^pkg/main\.go$`)},
			want:    false,
			wantErr: false,
		},
		{
			name:    "regex match at start",
			main:    "pkg/main.go",
			arr:     []string{"^pkg/main\\.go$"},
			regex:   map[string]*regexp.Regexp{"^pkg/main\\.go$": regexp.MustCompile(`^pkg/main\.go$`)},
			want:    true,
			wantErr: false,
		},
		// Full path matching
		{
			name:    "full path regex match",
			main:    "/home/user/project/pkg/main.go",
			arr:     []string{"/home/user/project/pkg/main.go"},
			regex:   map[string]*regexp.Regexp{"/home/user/project/pkg/main.go": regexp.MustCompile(`^/home/user/project/pkg/main\.go$`)},
			want:    true,
			wantErr: false,
		},
		// Case sensitivity
		{
			name:    "regex case sensitive no match",
			main:    "pkg/Main.go",
			arr:     []string{"pkg/main.go"},
			regex:   map[string]*regexp.Regexp{"pkg/main.go": regexp.MustCompile(`^pkg/main\.go$`)},
			want:    false,
			wantErr: false,
		},
		{
			name:    "regex case sensitive match",
			main:    "pkg/Main.go",
			arr:     []string{"pkg/Main.go"},
			regex:   map[string]*regexp.Regexp{"pkg/Main.go": regexp.MustCompile(`^pkg/Main\.go$`)},
			want:    true,
			wantErr: false,
		},
		// Empty main string
		{
			name:    "empty main with empty regex",
			main:    "",
			arr:     []string{""},
			regex:   map[string]*regexp.Regexp{"": regexp.MustCompile(`^$`)},
			want:    true,
			wantErr: false,
		},
		{
			name:    "empty main no match",
			main:    "",
			arr:     []string{"pkg/main.go"},
			regex:   map[string]*regexp.Regexp{"pkg/main.go": regexp.MustCompile(`^pkg/main\.go$`)},
			want:    false,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := HasInRegex(tt.main, tt.arr, tt.regex)
			if tt.wantErr {
				if err == nil {
					t.Errorf("HasInRegex(%q, %v, %v) expected error, got nil", tt.main, tt.arr, tt.regex)
				}
				return
			}
			if err != nil {
				t.Errorf("HasInRegex(%q, %v, %v) unexpected error: %v", tt.main, tt.arr, tt.regex, err)
				return
			}
			if got != tt.want {
				t.Errorf("HasInRegex(%q, %v, %v) = %v, want %v", tt.main, tt.arr, tt.regex, got, tt.want)
			}
		})
	}
}
