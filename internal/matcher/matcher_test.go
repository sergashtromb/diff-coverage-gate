package matcher

import (
	"sort"
	"testing"

	"diff-coverage-gate/pkg/result"
)

// entry is a local helper for test data.
type entry struct {
	name   string
	line   int
	status result.Status
}

func sortEntries(entries []entry) {
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].name != entries[j].name {
			return entries[i].name < entries[j].name
		}
		return entries[i].line < entries[j].line
	})
}

func buildEntries(entries []entry) result.Lines {
	l := result.NewLines()
	for _, e := range entries {
		l.Add(e.name, e.line, e.status)
	}
	return l
}

func TestMatch(t *testing.T) {
	tests := []struct {
		name     string
		diff     result.Lines // только ключи (name, line) важны, статус игнорируется
		cover    result.Lines
		expected []entry
	}{
		{
			name:  "line in cover is covered",
			diff:  buildEntries([]entry{{"file.go", 10, result.Covered}}),
			cover: buildEntries([]entry{{"file.go", 10, result.Covered}}),
			expected: []entry{
				{"file.go", 10, result.Covered},
			},
		},
		{
			name:  "line in cover is uncovered",
			diff:  buildEntries([]entry{{"file.go", 10, result.Uncovered}}),
			cover: buildEntries([]entry{{"file.go", 10, result.Uncovered}}),
			expected: []entry{
				{"file.go", 10, result.Uncovered},
			},
		},
		{
			name:  "line not in cover - not instrumented",
			diff:  buildEntries([]entry{{"file.go", 10, result.Covered}}),
			cover: result.NewLines(),
			expected: []entry{
				{"file.go", 10, result.NotInstrumented},
			},
		},
		{
			name:  "mixed - covered and not instrumented",
			diff:  buildEntries([]entry{{"file.go", 10, result.Covered}, {"file.go", 20, result.Uncovered}}),
			cover: buildEntries([]entry{{"file.go", 10, result.Covered}}),
			expected: []entry{
				{"file.go", 10, result.Covered},
				{"file.go", 20, result.NotInstrumented},
			},
		},
		{
			name:  "multiple files",
			diff:  buildEntries([]entry{{"a.go", 1, result.Covered}, {"b.go", 5, result.Uncovered}}),
			cover: buildEntries([]entry{{"a.go", 1, result.Covered}}),
			expected: []entry{
				{"a.go", 1, result.Covered},
				{"b.go", 5, result.NotInstrumented},
			},
		},
		{
			name:     "empty diff",
			diff:     result.NewLines(),
			cover:    buildEntries([]entry{{"file.go", 10, result.Covered}}),
			expected: nil,
		},
		{
			name:     "empty cover - all not instrumented",
			diff:     buildEntries([]entry{{"file.go", 10, result.Covered}}),
			cover:    result.NewLines(),
			expected: []entry{{"file.go", 10, result.NotInstrumented}},
		},
		{
			name:     "both empty",
			diff:     result.NewLines(),
			cover:    result.NewLines(),
			expected: nil,
		},
		{
			name:  "line in cover but not in diff - ignored",
			diff:  buildEntries([]entry{{"file.go", 10, result.Covered}}),
			cover: buildEntries([]entry{{"file.go", 10, result.Covered}, {"file.go", 20, result.Covered}}),
			expected: []entry{
				{"file.go", 10, result.Covered},
			},
		},
		{
			name:  "multiple lines same file mixed",
			diff:  buildEntries([]entry{{"file.go", 1, result.Covered}, {"file.go", 2, result.Uncovered}, {"file.go", 3, result.NotInstrumented}}),
			cover: buildEntries([]entry{{"file.go", 1, result.Covered}, {"file.go", 2, result.Uncovered}}),
			expected: []entry{
				{"file.go", 1, result.Covered},
				{"file.go", 2, result.Uncovered},
				{"file.go", 3, result.NotInstrumented},
			},
		},
		{
			name:  "diff status ignored - different diff status, same cover",
			diff:  buildEntries([]entry{{"file.go", 10, result.Covered}, {"file.go", 20, result.Uncovered}}),
			cover: buildEntries([]entry{{"file.go", 10, result.Covered}, {"file.go", 20, result.Covered}}),
			expected: []entry{
				{"file.go", 10, result.Covered},
				{"file.go", 20, result.Covered},
			},
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := Match(tt.diff, tt.cover)

			var gotEntries []entry
			got.ForEach(func(name string, line int, status result.Status) {
				gotEntries = append(gotEntries, entry{name, line, status})
			})

			sortEntries(gotEntries)
			sortEntries(tt.expected)

			if len(gotEntries) != len(tt.expected) {
				t.Fatalf("expected %d entries, got %d\nfull got: %+v", len(tt.expected), len(gotEntries), gotEntries)
			}

			for i, exp := range tt.expected {
				if i >= len(gotEntries) {
					t.Fatalf("missing entry at index %d: expected %+v", i, exp)
				}
				g := gotEntries[i]
				if g.name != exp.name || g.line != exp.line || g.status != exp.status {
					t.Errorf("entry[%d]: expected %+v, got %+v", i, exp, g)
				}
			}
		})
	}
}
