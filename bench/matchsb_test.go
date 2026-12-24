package bench

import (
	"diff-coverage-gate/internal/matcher"
	"diff-coverage-gate/pkg/result"
	"testing"
)

func buildDiffLines() result.Lines {
	l := result.NewLines()
	l.Add("diff-coverage-gate/pkg/service/user.go", 10, result.Covered)
	l.Add("diff-coverage-gate/pkg/service/user.go", 11, result.Uncovered)
	l.Add("diff-coverage-gate/pkg/service/user.go", 15, result.Covered)
	l.Add("diff-coverage-gate/pkg/service/user.go", 20, result.Uncovered)
	l.Add("diff-coverage-gate/pkg/service/user.go", 25, result.Covered)
	l.Add("diff-coverage-gate/pkg/service/user.go", 30, result.Uncovered)
	l.Add("diff-coverage-gate/pkg/service/user.go", 35, result.Covered)
	l.Add("diff-coverage-gate/pkg/service/user.go", 40, result.Uncovered)
	l.Add("diff-coverage-gate/pkg/service/user.go", 45, result.Covered)
	l.Add("diff-coverage-gate/pkg/service/user.go", 50, result.Uncovered)

	l.Add("diff-coverage-gate/pkg/repository/user_repo.go", 5, result.Covered)
	l.Add("diff-coverage-gate/pkg/repository/user_repo.go", 10, result.Uncovered)
	l.Add("diff-coverage-gate/pkg/repository/user_repo.go", 15, result.Covered)
	l.Add("diff-coverage-gate/pkg/repository/user_repo.go", 20, result.Uncovered)
	l.Add("diff-coverage-gate/pkg/repository/user_repo.go", 25, result.Covered)
	l.Add("diff-coverage-gate/pkg/repository/user_repo.go", 30, result.Uncovered)
	l.Add("diff-coverage-gate/pkg/repository/user_repo.go", 35, result.Covered)
	l.Add("diff-coverage-gate/pkg/repository/user_repo.go", 40, result.Uncovered)

	l.Add("diff-coverage-gate/internal/handler/user_handler.go", 1, result.Covered)
	l.Add("diff-coverage-gate/internal/handler/user_handler.go", 5, result.Uncovered)
	l.Add("diff-coverage-gate/internal/handler/user_handler.go", 10, result.Covered)
	l.Add("diff-coverage-gate/internal/handler/user_handler.go", 15, result.Uncovered)
	l.Add("diff-coverage-gate/internal/handler/user_handler.go", 20, result.Covered)
	l.Add("diff-coverage-gate/internal/handler/user_handler.go", 25, result.Uncovered)
	l.Add("diff-coverage-gate/internal/handler/user_handler.go", 30, result.Covered)
	l.Add("diff-coverage-gate/internal/handler/user_handler.go", 35, result.Uncovered)
	l.Add("diff-coverage-gate/internal/handler/user_handler.go", 40, result.Covered)
	l.Add("diff-coverage-gate/internal/handler/user_handler.go", 45, result.Uncovered)

	l.Add("diff-coverage-gate/pkg/auth/auth.go", 10, result.Uncovered)
	l.Add("diff-coverage-gate/pkg/auth/auth.go", 20, result.Uncovered)
	l.Add("diff-coverage-gate/pkg/auth/auth.go", 30, result.Uncovered)
	l.Add("diff-coverage-gate/pkg/auth/auth.go", 40, result.Uncovered)
	l.Add("diff-coverage-gate/pkg/auth/auth.go", 50, result.Uncovered)

	return l
}

func buildCoverLines() result.Lines {
	l := result.NewLines()

	l.Add("diff-coverage-gate/pkg/service/user.go", 10, result.Covered)
	l.Add("diff-coverage-gate/pkg/service/user.go", 11, result.Uncovered)
	l.Add("diff-coverage-gate/pkg/service/user.go", 15, result.Covered)
	l.Add("diff-coverage-gate/pkg/service/user.go", 20, result.Uncovered)
	l.Add("diff-coverage-gate/pkg/service/user.go", 25, result.Covered)
	l.Add("diff-coverage-gate/pkg/service/user.go", 30, result.Uncovered)
	l.Add("diff-coverage-gate/pkg/service/user.go", 35, result.Covered)
	l.Add("diff-coverage-gate/pkg/service/user.go", 40, result.Uncovered)
	l.Add("diff-coverage-gate/pkg/service/user.go", 45, result.Covered)
	l.Add("diff-coverage-gate/pkg/service/user.go", 50, result.Uncovered)

	l.Add("diff-coverage-gate/pkg/repository/user_repo.go", 5, result.Covered)
	l.Add("diff-coverage-gate/pkg/repository/user_repo.go", 10, result.Uncovered)
	l.Add("diff-coverage-gate/pkg/repository/user_repo.go", 15, result.Covered)
	l.Add("diff-coverage-gate/pkg/repository/user_repo.go", 20, result.Uncovered)
	l.Add("diff-coverage-gate/pkg/repository/user_repo.go", 25, result.Covered)
	l.Add("diff-coverage-gate/pkg/repository/user_repo.go", 30, result.Uncovered)
	l.Add("diff-coverage-gate/pkg/repository/user_repo.go", 35, result.Covered)
	l.Add("diff-coverage-gate/pkg/repository/user_repo.go", 40, result.Uncovered)

	l.Add("diff-coverage-gate/internal/handler/user_handler.go", 1, result.Covered)
	l.Add("diff-coverage-gate/internal/handler/user_handler.go", 5, result.Uncovered)
	l.Add("diff-coverage-gate/internal/handler/user_handler.go", 10, result.Covered)
	l.Add("diff-coverage-gate/internal/handler/user_handler.go", 15, result.Uncovered)
	l.Add("diff-coverage-gate/internal/handler/user_handler.go", 20, result.Covered)
	l.Add("diff-coverage-gate/internal/handler/user_handler.go", 25, result.Uncovered)
	l.Add("diff-coverage-gate/internal/handler/user_handler.go", 30, result.Covered)
	l.Add("diff-coverage-gate/internal/handler/user_handler.go", 35, result.Uncovered)
	l.Add("diff-coverage-gate/internal/handler/user_handler.go", 40, result.Covered)
	l.Add("diff-coverage-gate/internal/handler/user_handler.go", 45, result.Uncovered)

	return l
}

func BenchmarkMatch(b *testing.B) {
	diff := buildDiffLines()
	cover := buildCoverLines()

	b.ResetTimer()
	startProfile(b)

	for i := 0; i < b.N; i++ {
		result := matcher.Match(diff, cover)
		if result.CountAll() == 0 {
			b.Fatal("expected non-zero result")
		}
	}
}

func BenchmarkMatchLarge(b *testing.B) {
	diff := result.NewLines()
	cover := result.NewLines()

	for i := 0; i < 1000; i++ {
		file := "diff-coverage-gate/pkg/service/abc"
		if i > 100 {
			file = "diff-coverage-gate/pkg/repository/def"
		}
		if i > 500 {
			file = "diff-coverage-gate/internal/handler/ghi"
		}
		diff.Add(file, i, result.Covered)
		cover.Add(file, i, result.Covered)
	}

	b.ResetTimer()
	startProfile(b)

	for i := 0; i < b.N; i++ {
		result := matcher.Match(diff, cover)
		if result.CountAll() == 0 {
			b.Fatal("expected non-zero result")
		}
	}
}
