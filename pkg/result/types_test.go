package result

import "testing"

func TestLinesContains(t *testing.T) {
	t.Run("all ranges contained — returns true and empty Lines", func(t *testing.T) {
		l := Lines{
			Ln: map[string][]Diap{
				"file.go": {{Start: 1, End: 10}},
			},
		}

		newLines := Lines{
			Ln: map[string][]Diap{
				"file.go": {{Start: 3, End: 5}},
			},
		}

		passed, missing := l.Contains(newLines)
		if !passed {
			t.Error("expected passed == true")
		}
		if len(missing.Ln) != 0 {
			t.Errorf("expected empty Lines, got %+v", missing)
		}
	})

	t.Run("key missing in source — skipped (returns true)", func(t *testing.T) {
		l := Lines{
			Ln: map[string][]Diap{},
		}

		newLines := Lines{
			Ln: map[string][]Diap{
				"file.go": {{Start: 1, End: 5}},
			},
		}

		// Contains iterates over l.Ln keys; if l has no keys, nothing to check
		passed, _ := l.Contains(newLines)
		if !passed {
			t.Error("expected passed == true (no source keys to check)")
		}
	})

	t.Run("range partially outside — returns false with uncovered", func(t *testing.T) {
		l := Lines{
			Ln: map[string][]Diap{
				"file.go": {{Start: 1, End: 5}},
			},
		}

		newLines := Lines{
			Ln: map[string][]Diap{
				"file.go": {{Start: 3, End: 10}},
			},
		}

		passed, missing := l.Contains(newLines)
		if passed {
			t.Error("expected passed == false")
		}
		if len(missing.Ln) != 1 {
			t.Fatalf("expected 1 key in missing, got %d", len(missing.Ln))
		}
		missingDiaps := missing.Ln["file.go"]
		if len(missingDiaps) != 1 {
			t.Fatalf("expected 1 missing diap, got %d", len(missingDiaps))
		}
		if missingDiaps[0].Start != 3 || missingDiaps[0].End != 10 {
			t.Errorf("unexpected missing diap: %+v", missingDiaps[0])
		}
	})

	t.Run("multiple files, all contained", func(t *testing.T) {
		l := Lines{
			Ln: map[string][]Diap{
				"file_a.go": {{Start: 1, End: 20}},
				"file_b.go": {{Start: 5, End: 15}},
			},
		}

		newLines := Lines{
			Ln: map[string][]Diap{
				"file_a.go": {{Start: 5, End: 10}},
				"file_b.go": {{Start: 6, End: 14}},
			},
		}

		passed, missing := l.Contains(newLines)
		if !passed {
			t.Error("expected passed == true")
		}
		if len(missing.Ln) != 0 {
			t.Errorf("expected empty Lines, got %+v", missing)
		}
	})

	t.Run("multiple ranges in one file, some not contained", func(t *testing.T) {
		l := Lines{
			Ln: map[string][]Diap{
				"file.go": {
					{Start: 1, End: 5},
					{Start: 10, End: 20},
				},
			},
		}

		newLines := Lines{
			Ln: map[string][]Diap{
				"file.go": {
					{Start: 2, End: 4},   // contained in [1,5]
					{Start: 7, End: 9},   // NOT contained
					{Start: 12, End: 15}, // contained in [10,20]
				},
			},
		}

		passed, missing := l.Contains(newLines)
		if passed {
			t.Error("expected passed == false")
		}
		if len(missing.Ln) != 1 {
			t.Fatalf("expected 1 key in missing, got %d", len(missing.Ln))
		}
		missingDiaps := missing.Ln["file.go"]
		if len(missingDiaps) != 1 {
			t.Fatalf("expected 1 missing diap, got %d", len(missingDiaps))
		}
		if missingDiaps[0].Start != 7 || missingDiaps[0].End != 9 {
			t.Errorf("unexpected missing diap: %+v", missingDiaps[0])
		}
	})

	t.Run("newLines has extra key not in source — extra key is skipped", func(t *testing.T) {
		l := Lines{
			Ln: map[string][]Diap{
				"file_a.go": {{Start: 1, End: 5}},
			},
		}

		newLines := Lines{
			Ln: map[string][]Diap{
				"file_a.go": {{Start: 2, End: 3}},
				"file_b.go": {{Start: 1, End: 5}},
			},
		}

		// file_b.go is in newLines but not in l — skipped, only shared keys checked
		passed, _ := l.Contains(newLines)
		if !passed {
			t.Error("expected passed == true (file_b.go skipped, file_a.go contained)")
		}
	})

	t.Run("empty source — returns true (nothing to check)", func(t *testing.T) {
		l := Lines{
			Ln: map[string][]Diap{},
		}

		newLines := Lines{
			Ln: map[string][]Diap{
				"file.go": {{Start: 1, End: 5}},
			},
		}

		// No keys in l — loop body never executes, returns true
		passed, _ := l.Contains(newLines)
		if !passed {
			t.Error("expected passed == true (no source keys)")
		}
	})

	t.Run("exact match — returns true", func(t *testing.T) {
		l := Lines{
			Ln: map[string][]Diap{
				"file.go": {{Start: 1, End: 10}},
			},
		}

		newLines := Lines{
			Ln: map[string][]Diap{
				"file.go": {{Start: 1, End: 10}},
			},
		}

		passed, missing := l.Contains(newLines)
		if !passed {
			t.Error("expected passed == true")
		}
		if len(missing.Ln) != 0 {
			t.Error("expected empty Lines")
		}
	})

	t.Run("newLines empty — returns true", func(t *testing.T) {
		l := Lines{
			Ln: map[string][]Diap{
				"file.go": {{Start: 1, End: 10}},
			},
		}

		newLines := Lines{
			Ln: map[string][]Diap{},
		}

		passed, missing := l.Contains(newLines)
		if !passed {
			t.Error("expected passed == true")
		}
		if len(missing.Ln) != 0 {
			t.Error("expected empty Lines")
		}
	})

	t.Run("both empty — returns true", func(t *testing.T) {
		l := Lines{
			Ln: map[string][]Diap{},
		}

		newLines := Lines{
			Ln: map[string][]Diap{},
		}

		passed, missing := l.Contains(newLines)
		if !passed {
			t.Error("expected passed == true")
		}
		if len(missing.Ln) != 0 {
			t.Error("expected empty Lines")
		}
	})

	t.Run("range boundary equality — Start matches, End exceeds", func(t *testing.T) {
		l := Lines{
			Ln: map[string][]Diap{
				"file.go": {{Start: 5, End: 10}},
			},
		}

		newLines := Lines{
			Ln: map[string][]Diap{
				"file.go": {{Start: 5, End: 15}},
			},
		}

		passed, missing := l.Contains(newLines)
		if passed {
			t.Error("expected passed == false")
		}
		if len(missing.Ln) != 1 {
			t.Error("expected missing range")
		}
	})

	t.Run("range boundary equality — Start before, End matches", func(t *testing.T) {
		l := Lines{
			Ln: map[string][]Diap{
				"file.go": {{Start: 5, End: 10}},
			},
		}

		newLines := Lines{
			Ln: map[string][]Diap{
				"file.go": {{Start: 1, End: 10}},
			},
		}

		passed, missing := l.Contains(newLines)
		if passed {
			t.Error("expected passed == false")
		}
		if len(missing.Ln) != 1 {
			t.Error("expected missing range")
		}
	})
}
