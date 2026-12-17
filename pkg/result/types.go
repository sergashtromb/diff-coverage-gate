// Package result — см. status.go.
// Этот файл содержит агрегирующие типы для отчётов и проверки порогов.
package result

// Status — статус покрытия изменённой строки.
type Status string

const (
	Covered         Status = "covered"
	Uncovered       Status = "uncovered"
	NotInstrumented Status = "not_instrumented"
	Empty           Status = "empty"
)

type Lines struct {
	m map[string]map[int]Status
}

func NewLines() Lines {
	return Lines{m: map[string]map[int]Status{}}
}

func (l *Lines) Add(name string, line int, status Status) {

	_, ok := l.m[name]
	if ok {
		l.m[name][line] = status
	} else {
		l.m[name] = make(map[int]Status)
		l.m[name][line] = status
	}
}

func (l *Lines) AddSE(name string, line int) {
	l.Add(name, line, Empty)
}

func (l *Lines) Get(name string, line int) (Status, bool) {
	forName, ok := l.m[name]
	if !ok {
		return Empty, false
	}

	stats, ok := forName[line]
	if !ok {
		return Empty, false
	}

	return stats, true
}

func (l *Lines) ForEach(fn func(name string, line int, status Status)) {
	for key, data := range l.m {
		for line, stats := range data {
			fn(key, line, stats)
		}
	}
}
