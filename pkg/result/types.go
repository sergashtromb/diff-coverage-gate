// Package result — см. status.go.
// Этот файл содержит агрегирующие типы для отчётов и проверки порогов.
package result

import "fmt"

// Summary — общая сводка по diff coverage.
type Summary struct {
	ChangedExecutable    int     `json:"changed_executable"`
	Covered              int     `json:"covered"`
	Uncovered            int     `json:"uncovered"`
	NotInstrumented      int     `json:"not_instrumented"`
	CoveragePercentValue float64 `json:"coverage_percent"`
}

// CoveragePercent возвращает процент покрытия.
// Если changed_executable == 0, возвращает 100.0 (нет исполняемых строк — gate passes).
func (s Summary) CoveragePercent() float64 {
	if s.ChangedExecutable == 0 {
		return 100.0
	}
	return float64(s.Covered) / float64(s.ChangedExecutable) * 100
}

// String возвращает human-readable строку.
func (s Summary) String() string {
	return fmt.Sprintf("%d/%d (%.1f%%)", s.Covered, s.ChangedExecutable, s.CoveragePercentValue)
}

// PackageGate — проверка порога для одного пакета.

type PackageGate struct {
	Package        string       `json:"package"`
	Coverage       float64      `json:"coverage"`
	Threshold      float64      `json:"threshold"`
	Changed        int          `json:"changed"`
	Covered        int          `json:"covered"`
	Uncovered      int          `json:"uncovered"`
	Passed         bool         `json:"passed"`
	UncoveredLines []LineStatus `json:"uncovered_lines,omitempty"`
}

// GateResult — финальное решение PASS/FAIL.
type GateResult struct {
	Passed   bool                   `json:"passed"`
	Overall  Summary                `json:"overall"`
	Packages map[string]PackageGate `json:"packages,omitempty"`
	Errors   []string               `json:"errors,omitempty"`
}

type Lines struct {
	Ln map[string][]Diap
}

type Diap struct {
	Start int
	End   int
}
