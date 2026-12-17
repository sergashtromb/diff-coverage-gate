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
