package bench

import (
	"diff-coverage-gate/internal/gate"
	"diff-coverage-gate/pkg/result"
	"testing"
)

func buildGlobalStatus() result.GlobalStatus {
	l := result.NewLines()

	// pkg1 — 80% coverage (4 covered, 1 uncovered)
	l.Add("diff-coverage-gate/pkg1/a.go", 1, result.Covered)
	l.Add("diff-coverage-gate/pkg1/a.go", 2, result.Covered)
	l.Add("diff-coverage-gate/pkg1/a.go", 3, result.Covered)
	l.Add("diff-coverage-gate/pkg1/a.go", 4, result.Covered)
	l.Add("diff-coverage-gate/pkg1/a.go", 5, result.Uncovered)

	l.Add("diff-coverage-gate/pkg1/b.go", 1, result.Covered)
	l.Add("diff-coverage-gate/pkg1/b.go", 2, result.Covered)
	l.Add("diff-coverage-gate/pkg1/b.go", 3, result.Covered)
	l.Add("diff-coverage-gate/pkg1/b.go", 4, result.Covered)
	l.Add("diff-coverage-gate/pkg1/b.go", 5, result.Uncovered)

	// pkg2 — 100% coverage
	l.Add("diff-coverage-gate/pkg2/a.go", 1, result.Covered)
	l.Add("diff-coverage-gate/pkg2/a.go", 2, result.Covered)
	l.Add("diff-coverage-gate/pkg2/a.go", 3, result.Covered)

	// pkg3 — 50% coverage
	l.Add("diff-coverage-gate/pkg3/a.go", 1, result.Covered)
	l.Add("diff-coverage-gate/pkg3/a.go", 2, result.Uncovered)

	// pkg4 — not instrumented only
	l.Add("diff-coverage-gate/pkg4/a.go", 1, result.NotInstrumented)
	l.Add("diff-coverage-gate/pkg4/a.go", 2, result.NotInstrumented)

	// pkg5 — 90% coverage
	l.Add("diff-coverage-gate/pkg5/a.go", 1, result.Covered)
	l.Add("diff-coverage-gate/pkg5/a.go", 2, result.Covered)
	l.Add("diff-coverage-gate/pkg5/a.go", 3, result.Covered)
	l.Add("diff-coverage-gate/pkg5/a.go", 4, result.Covered)
	l.Add("diff-coverage-gate/pkg5/a.go", 5, result.Covered)
	l.Add("diff-coverage-gate/pkg5/a.go", 6, result.Covered)
	l.Add("diff-coverage-gate/pkg5/a.go", 7, result.Covered)
	l.Add("diff-coverage-gate/pkg5/a.go", 8, result.Covered)
	l.Add("diff-coverage-gate/pkg5/a.go", 9, result.Covered)
	l.Add("diff-coverage-gate/pkg5/a.go", 10, result.Uncovered)

	globalState := l.GetGlobalStatus()

	return globalState
}

func BenchmarkCheckByPercent(b *testing.B) {
	globalState := buildGlobalStatus()
	globalPercent := 70
	packPercent := map[string]int{
		"diff-coverage-gate/pkg1": 75,
		"diff-coverage-gate/pkg2": 90,
		"diff-coverage-gate/pkg3": 50,
		"diff-coverage-gate/pkg4": 60,
		"diff-coverage-gate/pkg5": 80,
	}

	b.ResetTimer()
	//startProfile(b)

	for i := 0; i < b.N; i++ {
		res := gate.CheckByPercent(globalState, globalPercent, packPercent)
		if !res.Passed {
			b.Fatal("expected Passed to be false for this config")
		}
	}
}

func buildGlobalStatusLarge() result.GlobalStatus {
	l := result.NewLines()

	for p := 0; p < 50; p++ {
		packName := "diff-coverage-gate/pkg" + string(rune('a'+p%26))
		for line := 1; line <= 200; line++ {
			if line%3 == 0 {
				l.Add(packName, line, result.Uncovered)
			} else {
				l.Add(packName, line, result.Covered)
			}
		}
	}

	return l.GetGlobalStatus()
}

func BenchmarkCheckByPercentLarge(b *testing.B) {
	globalState := buildGlobalStatusLarge()
	globalPercent := 66
	packPercent := make(map[string]int)
	for i := 0; i < 50; i++ {
		packName := "diff-coverage-gate/pkg" + string(rune('a'+i%26))
		packPercent[packName] = 66
	}

	b.ResetTimer()
	//startProfile(b)

	for i := 0; i < b.N; i++ {
		res := gate.CheckByPercent(globalState, globalPercent, packPercent)
		if res.PackagesPassed == nil {
			b.Fatal("expected non-nil PackagesPassed")
		}
	}
}
