// Package result определяет базовые типы данных для diff-coverage-gate.
// Этот пакет не содержит бизнес-логики — только data structures,
// которые используются как контракт между всеми остальными пакетами.
//
// Зависимости: никто не зависит от internal/, этот пакет зависит только от stdlib.
package result

// Status — статус покрытия изменённой строки.
type Status string

const (
	Covered         Status = "covered"
	Uncovered       Status = "uncovered"
	NotInstrumented Status = "not_instrumented"
)

// LineStatus — одна изменённая строка с её статусом покрытия.
type LineStatus struct {
	File   string `json:"file"`
	Line   int    `json:"line"`
	Status Status `json:"status"`
}

// IsExecutable возвращает true, если строка — исполняемый код.
// NotInstrumented строки (комментарии, объявления) не считаются исполняемыми.
func (l LineStatus) IsExecutable() bool {
	return l.Status != NotInstrumented
}
