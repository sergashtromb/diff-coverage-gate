// Package result — см. status.go.
// Этот файл содержит агрегирующие типы для отчётов и проверки порогов.
package result

// Status — статус покрытия изменённой строки.
type Status string

const (
	Covered         Status = "covered"
	Uncovered       Status = "uncovered"
	NotInstrumented Status = "not_instrumented"
)

type Lines struct {
	Ln map[string][]Diap
}

func (l *Lines) Add(name string, diap Diap) {
	_, ok := l.Ln[name]
	if ok {
		l.Ln[name] = append(l.Ln[name], diap)
	} else {
		l.Ln[name] = make([]Diap, 0)
		l.Ln[name] = append(l.Ln[name], diap)
	}
}

func NewLines() Lines {
	return Lines{
		Ln: map[string][]Diap{},
	}
}

func (l *Lines) Contains(newLines Lines) (bool, Lines) {

	res := true
	noRange := NewLines()

	for key, value := range l.Ln {

		data, ok := newLines.Ln[key]
		if !ok {
			continue
		}

		for _, diap := range data {
			isIn := false
			for _, trueDiap := range value {

				if trueDiap.Start <= diap.Start && trueDiap.End >= diap.End {
					isIn = true
					break
				}
			}

			if !isIn {
				res = false
				noRange.Add(key, diap)
			}
		}
	}

	return res, noRange
}

type Diap struct {
	Start int
	End   int
}
