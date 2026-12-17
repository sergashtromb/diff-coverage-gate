package result

import (
	"sort"
	"testing"
)

func TestNewLines(t *testing.T) {
	l := NewLines()

	if l.m == nil {
		t.Fatal("NewLines returned Lines with nil map")
	}

	if len(l.m) != 0 {
		t.Fatalf("expected empty map, got %d entries", len(l.m))
	}
}

func TestLines_Add(t *testing.T) {
	l := NewLines()

	l.Add("file.go", 10, Covered)
	l.Add("file.go", 20, Uncovered)
	l.Add("file2.go", 5, NotInstrumented)

	s, ok := l.Get("file.go", 10)
	if !ok || s != Covered {
		t.Errorf("expected Covered, got %s, %v", s, ok)
	}

	s, ok = l.Get("file.go", 20)
	if !ok || s != Uncovered {
		t.Errorf("expected Uncovered, got %s, %v", s, ok)
	}

	s, ok = l.Get("file2.go", 5)
	if !ok || s != NotInstrumented {
		t.Errorf("expected NotInstrumented, got %s, %v", s, ok)
	}
}

func TestLines_Add_Overwrite(t *testing.T) {
	l := NewLines()

	l.Add("file.go", 10, Covered)
	l.Add("file.go", 10, Uncovered)

	s, ok := l.Get("file.go", 10)
	if !ok || s != Uncovered {
		t.Errorf("expected Uncovered (overwritten), got %s, %v", s, ok)
	}
}

func TestLines_Get_NotFound(t *testing.T) {
	l := NewLines()

	// nonexistent file
	s, ok := l.Get("no.go", 1)
	if ok || s != Empty {
		t.Errorf("expected Empty, false for nonexistent file, got %s, %v", s, ok)
	}

	// existing file, nonexistent line
	l.Add("file.go", 10, Covered)
	s, ok = l.Get("file.go", 99)
	if ok || s != Empty {
		t.Errorf("expected Empty, false for nonexistent line, got %s, %v", s, ok)
	}
}

func TestLines_ForEach(t *testing.T) {
	l := NewLines()

	l.Add("a.go", 1, Covered)
	l.Add("a.go", 2, Uncovered)
	l.Add("b.go", 3, Empty)

	type entry struct {
		name   string
		line   int
		status Status
	}

	var got []entry
	l.ForEach(func(name string, line int, status Status) {
		got = append(got, entry{name, line, status})
	})

	if len(got) != 3 {
		t.Fatalf("expected 3 entries, got %d", len(got))
	}

	// Sort for deterministic comparison
	sort.Slice(got, func(i, j int) bool {
		if got[i].name != got[j].name {
			return got[i].name < got[j].name
		}
		return got[i].line < got[j].line
	})

	expected := []entry{
		{"a.go", 1, Covered},
		{"a.go", 2, Uncovered},
		{"b.go", 3, Empty},
	}

	for i, exp := range expected {
		if got[i].name != exp.name || got[i].line != exp.line || got[i].status != exp.status {
			t.Errorf("entry[%d]: expected %+v, got %+v", i, exp, got[i])
		}
	}
}

func TestLines_ForEach_Empty(t *testing.T) {
	l := NewLines()

	called := false
	l.ForEach(func(string, int, Status) {
		called = true
	})

	if called {
		t.Error("ForEach should not call callback on empty Lines")
	}
}

func TestLines_StatusConstants(t *testing.T) {
	// Verify all status constants have expected string values
	tests := []struct {
		s      Status
		expect string
	}{
		{Covered, "covered"},
		{Uncovered, "uncovered"},
		{NotInstrumented, "not_instrumented"},
		{Empty, "empty"},
	}

	for _, tt := range tests {
		if string(tt.s) != tt.expect {
			t.Errorf("Status %q != %q", tt.s, tt.expect)
		}
	}
}

func TestLines_MultipleLinesSameFile(t *testing.T) {
	l := NewLines()

	// Add many lines to one file
	for i := 1; i <= 100; i++ {
		if i%2 == 0 {
			l.Add("big.go", i, Covered)
		} else {
			l.Add("big.go", i, Uncovered)
		}
	}

	// Verify all lines
	for i := 1; i <= 100; i++ {
		expected := Covered
		if i%2 != 0 {
			expected = Uncovered
		}

		s, ok := l.Get("big.go", i)
		if !ok || s != expected {
			t.Errorf("line %d: expected %s, got %s, %v", i, expected, s, ok)
		}
	}

	// Verify count via ForEach
	count := 0
	l.ForEach(func(string, int, Status) {
		count++
	})

	if count != 100 {
		t.Errorf("expected 100 entries, got %d", count)
	}
}

func TestLines_IterationOrderNotGuaranteed(t *testing.T) {
	l := NewLines()

	l.Add("f.go", 1, Covered)
	l.Add("f.go", 2, Uncovered)
	l.Add("f.go", 3, Empty)

	// Run ForEach multiple times and verify all entries are always present
	// (but order may vary since map iteration is not ordered)
	for run := 0; run < 10; run++ {
		seen := make(map[int]Status)
		l.ForEach(func(_ string, line int, status Status) {
			seen[line] = status
		})

		if len(seen) != 3 {
			t.Fatalf("run %d: expected 3 entries, got %d", run, len(seen))
		}
		if seen[1] != Covered {
			t.Errorf("run %d: line 1 = %s, want Covered", run, seen[1])
		}
		if seen[2] != Uncovered {
			t.Errorf("run %d: line 2 = %s, want Uncovered", run, seen[2])
		}
		if seen[3] != Empty {
			t.Errorf("run %d: line 3 = %s, want Empty", run, seen[3])
		}
	}
}

func TestLines_CountAll(t *testing.T) {
	tests := []struct {
		name string
		add  []struct {
			name   string
			line   int
			status Status
		}
		want int
	}{
		{
			name: "empty",
			want: 0,
		},
		{
			name: "single entry",
			add: []struct {
				name   string
				line   int
				status Status
			}{
				{"f.go", 1, Covered},
			},
			want: 1,
		},
		{
			name: "multiple files",
			add: []struct {
				name   string
				line   int
				status Status
			}{
				{"a.go", 1, Covered},
				{"a.go", 2, Uncovered},
				{"b.go", 1, NotInstrumented},
				{"b.go", 5, Empty},
			},
			want: 4,
		},
		{
			name: "all statuses",
			add: []struct {
				name   string
				line   int
				status Status
			}{
				{"f.go", 1, Covered},
				{"f.go", 2, Uncovered},
				{"f.go", 3, NotInstrumented},
				{"f.go", 4, Empty},
				{"f.go", 5, Covered},
			},
			want: 5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := NewLines()
			for _, a := range tt.add {
				l.Add(a.name, a.line, a.status)
			}
			got := l.CountAll()
			if got != tt.want {
				t.Errorf("CountAll() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestLines_CountByStatus(t *testing.T) {
	tests := []struct {
		name string
		add  []struct {
			name   string
			line   int
			status Status
		}
		stat Status
		want int
	}{
		{
			name: "empty lines",
			stat: Covered,
			want: 0,
		},
		{
			name: "single covered",
			add: []struct {
				name   string
				line   int
				status Status
			}{
				{"f.go", 1, Covered},
			},
			stat: Covered,
			want: 1,
		},
		{
			name: "mixed statuses count covered",
			add: []struct {
				name   string
				line   int
				status Status
			}{
				{"f.go", 1, Covered},
				{"f.go", 2, Uncovered},
				{"f.go", 3, Covered},
				{"f.go", 4, NotInstrumented},
				{"f.go", 5, Covered},
			},
			stat: Covered,
			want: 3,
		},
		{
			name: "mixed statuses count uncovered",
			add: []struct {
				name   string
				line   int
				status Status
			}{
				{"f.go", 1, Covered},
				{"f.go", 2, Uncovered},
				{"f.go", 3, Covered},
				{"f.go", 4, Uncovered},
			},
			stat: Uncovered,
			want: 2,
		},
		{
			name: "count not instrumented",
			add: []struct {
				name   string
				line   int
				status Status
			}{
				{"f.go", 1, NotInstrumented},
				{"f.go", 2, Covered},
				{"f.go", 3, NotInstrumented},
			},
			stat: NotInstrumented,
			want: 2,
		},
		{
			name: "count empty",
			add: []struct {
				name   string
				line   int
				status Status
			}{
				{"f.go", 1, Empty},
				{"f.go", 2, Empty},
				{"f.go", 3, Covered},
			},
			stat: Empty,
			want: 2,
		},
		{
			name: "no matching status",
			add: []struct {
				name   string
				line   int
				status Status
			}{
				{"f.go", 1, Covered},
				{"f.go", 2, Covered},
			},
			stat: Uncovered,
			want: 0,
		},
		{
			name: "cross-file mixed",
			add: []struct {
				name   string
				line   int
				status Status
			}{
				{"a.go", 1, Covered},
				{"a.go", 2, Uncovered},
				{"b.go", 1, Covered},
				{"b.go", 2, NotInstrumented},
				{"c.go", 1, Uncovered},
			},
			stat: Covered,
			want: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := NewLines()
			for _, a := range tt.add {
				l.Add(a.name, a.line, a.status)
			}
			got := l.CountByStatus(tt.stat)
			if got != tt.want {
				t.Errorf("CountByStatus(%q) = %d, want %d", tt.stat, got, tt.want)
			}
		})
	}
}

func TestLines_GetStatus(t *testing.T) {
	tests := []struct {
		name string
		add  []struct {
			name   string
			line   int
			status Status
		}
		want LinesStatus
	}{
		{
			name: "empty",
			want: LinesStatus{
				Covered:         0,
				UnCovered:       0,
				NotInstrumented: 0,
				ChangeEx:        0,
				CoverPercent:    0,
			},
		},
		{
			name: "all covered",
			add: []struct {
				name   string
				line   int
				status Status
			}{
				{"f.go", 1, Covered},
				{"f.go", 2, Covered},
				{"f.go", 3, Covered},
			},
			want: LinesStatus{
				Covered:         3,
				UnCovered:       0,
				NotInstrumented: 0,
				ChangeEx:        3,
				CoverPercent:    100,
			},
		},
		{
			name: "all uncovered",
			add: []struct {
				name   string
				line   int
				status Status
			}{
				{"f.go", 1, Uncovered},
				{"f.go", 2, Uncovered},
			},
			want: LinesStatus{
				Covered:         0,
				UnCovered:       2,
				NotInstrumented: 0,
				ChangeEx:        2,
				CoverPercent:    0,
			},
		},
		{
			name: "50 percent coverage",
			add: []struct {
				name   string
				line   int
				status Status
			}{
				{"f.go", 1, Covered},
				{"f.go", 2, Covered},
				{"f.go", 3, Uncovered},
				{"f.go", 4, Uncovered},
			},
			want: LinesStatus{
				Covered:         2,
				UnCovered:       2,
				NotInstrumented: 0,
				ChangeEx:        4,
				CoverPercent:    50,
			},
		},
		{
			name: "with not instrumented",
			add: []struct {
				name   string
				line   int
				status Status
			}{
				{"f.go", 1, Covered},
				{"f.go", 2, Uncovered},
				{"f.go", 3, NotInstrumented},
				{"f.go", 4, NotInstrumented},
			},
			want: LinesStatus{
				Covered:         1,
				UnCovered:       1,
				NotInstrumented: 2,
				ChangeEx:        2,
				CoverPercent:    50,
			},
		},
		{
			name: "with empty status",
			add: []struct {
				name   string
				line   int
				status Status
			}{
				{"f.go", 1, Covered},
				{"f.go", 2, Empty},
				{"f.go", 3, Uncovered},
			},
			want: LinesStatus{
				Covered:         1,
				UnCovered:       1,
				NotInstrumented: 0,
				ChangeEx:        2,
				CoverPercent:    50,
			},
		},
		{
			name: "cross files",
			add: []struct {
				name   string
				line   int
				status Status
			}{
				{"a.go", 1, Covered},
				{"a.go", 2, Covered},
				{"a.go", 3, Uncovered},
				{"b.go", 1, Covered},
				{"b.go", 2, Uncovered},
				{"b.go", 3, Uncovered},
				{"b.go", 4, NotInstrumented},
			},
			want: LinesStatus{
				Covered:         3,
				UnCovered:       3,
				NotInstrumented: 1,
				ChangeEx:        6,
				CoverPercent:    50,
			},
		},
		{
			name: "90 percent coverage",
			add: []struct {
				name   string
				line   int
				status Status
			}{
				{"f.go", 1, Covered},
				{"f.go", 2, Covered},
				{"f.go", 3, Covered},
				{"f.go", 4, Covered},
				{"f.go", 5, Covered},
				{"f.go", 6, Covered},
				{"f.go", 7, Covered},
				{"f.go", 8, Covered},
				{"f.go", 9, Covered},
				{"f.go", 10, Uncovered},
			},
			want: LinesStatus{
				Covered:         9,
				UnCovered:       1,
				NotInstrumented: 0,
				ChangeEx:        10,
				CoverPercent:    90,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := NewLines()
			for _, a := range tt.add {
				l.Add(a.name, a.line, a.status)
			}
			got := l.GetStatus()
			if got != tt.want {
				t.Errorf("GetStatus() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestLines_GetStatusByPackage(t *testing.T) {
	tests := []struct {
		name string
		add  []struct {
			name   string
			line   int
			status Status
		}
		packagePath string
		want        LinesStatus
	}{
		{
			name:        "empty lines",
			packagePath: "github.com/example/pkg",
			want: LinesStatus{
				Covered:         0,
				UnCovered:       0,
				NotInstrumented: 0,
				ChangeEx:        0,
				CoverPercent:    0,
			},
		},
		{
			name: "single package all covered",
			add: []struct {
				name   string
				line   int
				status Status
			}{
				{"github.com/example/pkg/a.go", 1, Covered},
				{"github.com/example/pkg/a.go", 2, Covered},
				{"github.com/example/pkg/b.go", 1, Covered},
			},
			packagePath: "github.com/example/pkg",
			want: LinesStatus{
				Covered:         3,
				UnCovered:       0,
				NotInstrumented: 0,
				ChangeEx:        3,
				CoverPercent:    100,
			},
		},
		{
			name: "single package all uncovered",
			add: []struct {
				name   string
				line   int
				status Status
			}{
				{"github.com/example/pkg/a.go", 1, Uncovered},
				{"github.com/example/pkg/a.go", 2, Uncovered},
			},
			packagePath: "github.com/example/pkg",
			want: LinesStatus{
				Covered:         0,
				UnCovered:       2,
				NotInstrumented: 0,
				ChangeEx:        2,
				CoverPercent:    0,
			},
		},
		{
			name: "single package 50 percent coverage",
			add: []struct {
				name   string
				line   int
				status Status
			}{
				{"github.com/example/pkg/a.go", 1, Covered},
				{"github.com/example/pkg/a.go", 2, Covered},
				{"github.com/example/pkg/a.go", 3, Uncovered},
				{"github.com/example/pkg/a.go", 4, Uncovered},
			},
			packagePath: "github.com/example/pkg",
			want: LinesStatus{
				Covered:         2,
				UnCovered:       2,
				NotInstrumented: 0,
				ChangeEx:        4,
				CoverPercent:    50,
			},
		},
		{
			name: "single package with not instrumented",
			add: []struct {
				name   string
				line   int
				status Status
			}{
				{"github.com/example/pkg/a.go", 1, Covered},
				{"github.com/example/pkg/a.go", 2, Uncovered},
				{"github.com/example/pkg/a.go", 3, NotInstrumented},
				{"github.com/example/pkg/a.go", 4, NotInstrumented},
			},
			packagePath: "github.com/example/pkg",
			want: LinesStatus{
				Covered:         1,
				UnCovered:       1,
				NotInstrumented: 2,
				ChangeEx:        2,
				CoverPercent:    50,
			},
		},
		{
			name: "single package with empty status",
			add: []struct {
				name   string
				line   int
				status Status
			}{
				{"github.com/example/pkg/a.go", 1, Covered},
				{"github.com/example/pkg/a.go", 2, Empty},
				{"github.com/example/pkg/a.go", 3, Uncovered},
			},
			packagePath: "github.com/example/pkg",
			want: LinesStatus{
				Covered:         1,
				UnCovered:       1,
				NotInstrumented: 0,
				ChangeEx:        2,
				CoverPercent:    50,
			},
		},
		{
			name: "multiple packages filter by first",
			add: []struct {
				name   string
				line   int
				status Status
			}{
				{"github.com/example/pkg/a.go", 1, Covered},
				{"github.com/example/pkg/a.go", 2, Covered},
				{"github.com/example/pkg/a.go", 3, Uncovered},
				{"github.com/example/other/b.go", 1, Covered},
				{"github.com/example/other/b.go", 2, Covered},
				{"github.com/example/other/b.go", 3, Covered},
			},
			packagePath: "github.com/example/pkg",
			want: LinesStatus{
				Covered:         2,
				UnCovered:       1,
				NotInstrumented: 0,
				ChangeEx:        3,
				CoverPercent:    66,
			},
		},
		{
			name: "multiple packages filter by second",
			add: []struct {
				name   string
				line   int
				status Status
			}{
				{"github.com/example/pkg/a.go", 1, Covered},
				{"github.com/example/pkg/a.go", 2, Covered},
				{"github.com/example/pkg/a.go", 3, Uncovered},
				{"github.com/example/other/b.go", 1, Covered},
				{"github.com/example/other/b.go", 2, Covered},
				{"github.com/example/other/b.go", 3, Covered},
			},
			packagePath: "github.com/example/other",
			want: LinesStatus{
				Covered:         3,
				UnCovered:       0,
				NotInstrumented: 0,
				ChangeEx:        3,
				CoverPercent:    100,
			},
		},
		{
			name: "nested packages filter by inner",
			add: []struct {
				name   string
				line   int
				status Status
			}{
				{"github.com/example/pkg/sub/a.go", 1, Covered},
				{"github.com/example/pkg/sub/a.go", 2, Uncovered},
				{"github.com/example/pkg/b.go", 1, Covered},
				{"github.com/example/other/c.go", 1, Covered},
			},
			packagePath: "github.com/example/pkg/sub",
			want: LinesStatus{
				Covered:         1,
				UnCovered:       1,
				NotInstrumented: 0,
				ChangeEx:        2,
				CoverPercent:    50,
			},
		},
		{
			name: "nested packages filter by outer",
			add: []struct {
				name   string
				line   int
				status Status
			}{
				{"github.com/example/pkg/sub/a.go", 1, Covered},
				{"github.com/example/pkg/sub/a.go", 2, Uncovered},
				{"github.com/example/pkg/b.go", 1, Covered},
				{"github.com/example/other/c.go", 1, Covered},
			},
			packagePath: "github.com/example/pkg",
			want: LinesStatus{
				Covered:         2,
				UnCovered:       1,
				NotInstrumented: 0,
				ChangeEx:        3,
				CoverPercent:    66,
			},
		},
		{
			name: "nonexistent package returns empty",
			add: []struct {
				name   string
				line   int
				status Status
			}{
				{"github.com/example/pkg/a.go", 1, Covered},
				{"github.com/example/pkg/a.go", 2, Uncovered},
			},
			packagePath: "github.com/example/missing",
			want: LinesStatus{
				Covered:         0,
				UnCovered:       0,
				NotInstrumented: 0,
				ChangeEx:        0,
				CoverPercent:    0,
			},
		},
		{
			name: "cross-file mixed statuses",
			add: []struct {
				name   string
				line   int
				status Status
			}{
				{"github.com/example/pkg/a.go", 1, Covered},
				{"github.com/example/pkg/a.go", 2, Uncovered},
				{"github.com/example/pkg/b.go", 1, Covered},
				{"github.com/example/pkg/b.go", 2, NotInstrumented},
				{"github.com/example/pkg/c.go", 1, Uncovered},
			},
			packagePath: "github.com/example/pkg",
			want: LinesStatus{
				Covered:         2,
				UnCovered:       2,
				NotInstrumented: 1,
				ChangeEx:        4,
				CoverPercent:    50,
			},
		},
		{
			name: "90 percent coverage",
			add: []struct {
				name   string
				line   int
				status Status
			}{
				{"github.com/example/pkg/a.go", 1, Covered},
				{"github.com/example/pkg/a.go", 2, Covered},
				{"github.com/example/pkg/a.go", 3, Covered},
				{"github.com/example/pkg/a.go", 4, Covered},
				{"github.com/example/pkg/a.go", 5, Covered},
				{"github.com/example/pkg/a.go", 6, Covered},
				{"github.com/example/pkg/a.go", 7, Covered},
				{"github.com/example/pkg/a.go", 8, Covered},
				{"github.com/example/pkg/a.go", 9, Covered},
				{"github.com/example/pkg/a.go", 10, Uncovered},
			},
			packagePath: "github.com/example/pkg",
			want: LinesStatus{
				Covered:         9,
				UnCovered:       1,
				NotInstrumented: 0,
				ChangeEx:        10,
				CoverPercent:    90,
			},
		},
		{
			name: "only not instrumented and empty",
			add: []struct {
				name   string
				line   int
				status Status
			}{
				{"github.com/example/pkg/a.go", 1, NotInstrumented},
				{"github.com/example/pkg/a.go", 2, Empty},
				{"github.com/example/pkg/a.go", 3, NotInstrumented},
				{"github.com/example/pkg/a.go", 4, Empty},
			},
			packagePath: "github.com/example/pkg",
			want: LinesStatus{
				Covered:         0,
				UnCovered:       0,
				NotInstrumented: 2,
				ChangeEx:        0,
				CoverPercent:    0,
			},
		},
		{
			name: "single entry",
			add: []struct {
				name   string
				line   int
				status Status
			}{
				{"github.com/example/pkg/a.go", 42, Covered},
			},
			packagePath: "github.com/example/pkg",
			want: LinesStatus{
				Covered:         1,
				UnCovered:       0,
				NotInstrumented: 0,
				ChangeEx:        1,
				CoverPercent:    100,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := NewLines()
			for _, a := range tt.add {
				l.Add(a.name, a.line, a.status)
			}
			got := l.GetStatusByPackage(tt.packagePath)
			if got != tt.want {
				t.Errorf("GetStatusByPackage(%q) = %+v, want %+v", tt.packagePath, got, tt.want)
			}
		})
	}
}

func TestLines_GetGlobalStatus(t *testing.T) {
	tests := []struct {
		name string
		add  []struct {
			name   string
			line   int
			status Status
		}
		want GlobalStatus
	}{
		{
			name: "empty lines",
			want: GlobalStatus{
				GStatus: LinesStatus{
					Covered:         0,
					UnCovered:       0,
					NotInstrumented: 0,
					ChangeEx:        0,
					CoverPercent:    0,
				},
				ByPackage: map[string]LinesStatus{},
			},
		},
		{
			name: "single file single package",
			add: []struct {
				name   string
				line   int
				status Status
			}{
				{"pkg/a.go", 1, Covered},
				{"pkg/a.go", 2, Covered},
				{"pkg/a.go", 3, Uncovered},
			},
			want: GlobalStatus{
				GStatus: LinesStatus{
					Covered:         2,
					UnCovered:       1,
					NotInstrumented: 0,
					ChangeEx:        3,
					CoverPercent:    66,
				},
				ByPackage: map[string]LinesStatus{
					"pkg": {
						Covered:         2,
						UnCovered:       1,
						NotInstrumented: 0,
						ChangeEx:        3,
						CoverPercent:    66,
					},
				},
			},
		},
		{
			name: "multiple packages",
			add: []struct {
				name   string
				line   int
				status Status
			}{
				{"pkg1/a.go", 1, Covered},
				{"pkg1/a.go", 2, Uncovered},
				{"pkg2/b.go", 1, Covered},
				{"pkg2/b.go", 2, Covered},
				{"pkg2/b.go", 3, Covered},
			},
			want: GlobalStatus{
				GStatus: LinesStatus{
					Covered:         4,
					UnCovered:       1,
					NotInstrumented: 0,
					ChangeEx:        5,
					CoverPercent:    80,
				},
				ByPackage: map[string]LinesStatus{
					"pkg1": {
						Covered:         1,
						UnCovered:       1,
						NotInstrumented: 0,
						ChangeEx:        2,
						CoverPercent:    50,
					},
					"pkg2": {
						Covered:         3,
						UnCovered:       0,
						NotInstrumented: 0,
						ChangeEx:        3,
						CoverPercent:    100,
					},
				},
			},
		},
		{
			name: "with not instrumented and empty",
			add: []struct {
				name   string
				line   int
				status Status
			}{
				{"pkg/a.go", 1, Covered},
				{"pkg/a.go", 2, NotInstrumented},
				{"pkg/a.go", 3, Empty},
				{"pkg/a.go", 4, Uncovered},
			},
			want: GlobalStatus{
				GStatus: LinesStatus{
					Covered:         1,
					UnCovered:       1,
					NotInstrumented: 1,
					ChangeEx:        2,
					CoverPercent:    50,
				},
				ByPackage: map[string]LinesStatus{
					"pkg": {
						Covered:         1,
						UnCovered:       1,
						NotInstrumented: 1,
						ChangeEx:        2,
						CoverPercent:    50,
					},
				},
			},
		},
		{
			name: "nested packages",
			add: []struct {
				name   string
				line   int
				status Status
			}{
				{"pkg/sub/a.go", 1, Covered},
				{"pkg/sub/a.go", 2, Uncovered},
				{"pkg/b.go", 1, Covered},
				{"other/c.go", 1, Covered},
			},
			want: GlobalStatus{
				GStatus: LinesStatus{
					Covered:         3,
					UnCovered:       1,
					NotInstrumented: 0,
					ChangeEx:        4,
					CoverPercent:    75,
				},
				ByPackage: map[string]LinesStatus{
					"pkg": {
						Covered:         2,
						UnCovered:       1,
						NotInstrumented: 0,
						ChangeEx:        3,
						CoverPercent:    66,
					},
					"pkg/sub": {
						Covered:         1,
						UnCovered:       1,
						NotInstrumented: 0,
						ChangeEx:        2,
						CoverPercent:    50,
					},
					"other": {
						Covered:         1,
						UnCovered:       0,
						NotInstrumented: 0,
						ChangeEx:        1,
						CoverPercent:    100,
					},
				},
			},
		},
		{
			name: "100 percent coverage",
			add: []struct {
				name   string
				line   int
				status Status
			}{
				{"pkg/a.go", 1, Covered},
				{"pkg/a.go", 2, Covered},
				{"pkg/b.go", 1, Covered},
				{"other/c.go", 1, Covered},
			},
			want: GlobalStatus{
				GStatus: LinesStatus{
					Covered:         4,
					UnCovered:       0,
					NotInstrumented: 0,
					ChangeEx:        4,
					CoverPercent:    100,
				},
				ByPackage: map[string]LinesStatus{
					"pkg": {
						Covered:         3,
						UnCovered:       0,
						NotInstrumented: 0,
						ChangeEx:        3,
						CoverPercent:    100,
					},
					"other": {
						Covered:         1,
						UnCovered:       0,
						NotInstrumented: 0,
						ChangeEx:        1,
						CoverPercent:    100,
					},
				},
			},
		},
		{
			name: "0 percent coverage",
			add: []struct {
				name   string
				line   int
				status Status
			}{
				{"pkg/a.go", 1, Uncovered},
				{"pkg/a.go", 2, Uncovered},
				{"other/b.go", 1, Uncovered},
			},
			want: GlobalStatus{
				GStatus: LinesStatus{
					Covered:         0,
					UnCovered:       3,
					NotInstrumented: 0,
					ChangeEx:        3,
					CoverPercent:    0,
				},
				ByPackage: map[string]LinesStatus{
					"pkg": {
						Covered:         0,
						UnCovered:       2,
						NotInstrumented: 0,
						ChangeEx:        2,
						CoverPercent:    0,
					},
					"other": {
						Covered:         0,
						UnCovered:       1,
						NotInstrumented: 0,
						ChangeEx:        1,
						CoverPercent:    0,
					},
				},
			},
		},
		{
			name: "single entry",
			add: []struct {
				name   string
				line   int
				status Status
			}{
				{"pkg/a.go", 42, Covered},
			},
			want: GlobalStatus{
				GStatus: LinesStatus{
					Covered:         1,
					UnCovered:       0,
					NotInstrumented: 0,
					ChangeEx:        1,
					CoverPercent:    100,
				},
				ByPackage: map[string]LinesStatus{
					"pkg": {
						Covered:         1,
						UnCovered:       0,
						NotInstrumented: 0,
						ChangeEx:        1,
						CoverPercent:    100,
					},
				},
			},
		},
		{
			name: "only not instrumented and empty",
			add: []struct {
				name   string
				line   int
				status Status
			}{
				{"pkg/a.go", 1, NotInstrumented},
				{"pkg/a.go", 2, Empty},
				{"other/b.go", 1, NotInstrumented},
			},
			want: GlobalStatus{
				GStatus: LinesStatus{
					Covered:         0,
					UnCovered:       0,
					NotInstrumented: 2,
					ChangeEx:        0,
					CoverPercent:    0,
				},
				ByPackage: map[string]LinesStatus{
					"pkg": {
						Covered:         0,
						UnCovered:       0,
						NotInstrumented: 1,
						ChangeEx:        0,
						CoverPercent:    0,
					},
					"other": {
						Covered:         0,
						UnCovered:       0,
						NotInstrumented: 1,
						ChangeEx:        0,
						CoverPercent:    0,
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := NewLines()
			for _, a := range tt.add {
				l.Add(a.name, a.line, a.status)
			}
			got := l.GetGlobalStatus()
			if got.GStatus != tt.want.GStatus {
				t.Errorf("GetGlobalStatus().GStatus = %+v, want %+v", got.GStatus, tt.want.GStatus)
			}
			if len(got.ByPackage) != len(tt.want.ByPackage) {
				t.Errorf("GetGlobalStatus().ByPackage: got %d packages, want %d", len(got.ByPackage), len(tt.want.ByPackage))
			}
			for pack, wantStat := range tt.want.ByPackage {
				gotStat, ok := got.ByPackage[pack]
				if !ok {
					t.Errorf("GetGlobalStatus().ByPackage: missing package %q", pack)
					continue
				}
				if gotStat != wantStat {
					t.Errorf("GetGlobalStatus().ByPackage(%q) = %+v, want %+v", pack, gotStat, wantStat)
				}
			}
		})
	}
}
