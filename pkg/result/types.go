// Package result — см. status.go.
// Этот файл содержит агрегирующие типы для отчётов и проверки порогов.
package result

import (
	"iter"
	"path/filepath"
	"strings"
)

// Status — статус покрытия изменённой строки.
type Status string

const (
	Covered         Status = "covered"
	Uncovered       Status = "uncovered"
	NotInstrumented Status = "not_instrumented"
	Empty           Status = "empty"
)

type Report struct {
	Overall   LinesStatus           `json:"overall"`
	Threshold int                   `json:"threshold"`
	Packages  map[string]PackReport `json:"packages"`
	Passed    bool                  `json:"passed"`
}

type PackReport struct {
	Covered      int  `json:"covered"`
	UnCovered    int  `json:"uncovered"`
	NotInstrum   int  `json:"not_instrumented"`
	ChangeEx     int  `json:"change_ex"`
	CoverPercent int  `json:"cover_percent"`
	Passed       bool `json:"passed"`
}

func NewPackReport(stat LinesStatus, passed bool) PackReport {
	return PackReport{
		Covered:      stat.Covered,
		UnCovered:    stat.UnCovered,
		NotInstrum:   stat.NotInstrumented,
		ChangeEx:     stat.ChangeEx,
		CoverPercent: stat.CoverPercent,
		Passed:       passed,
	}
}

type Conclusion struct {
	GStatus        GlobalStatus
	Passed         bool
	PackagesPassed map[string]bool
}

type GlobalStatus struct {
	GStatus   LinesStatus
	ByPackage map[string]LinesStatus
	Detail    Lines
}

type LinesStatus struct {
	Covered         int `json:"covered"`
	UnCovered       int `json:"uncovered"`
	NotInstrumented int `json:"not_instrumented"`
	ChangeEx        int `json:"change_ex"`
	CoverPercent    int `json:"cover_percent"`
}

type LineDetail struct {
	Key    string
	Line   int
	Status Status
}

type Lines struct {
	m map[string]map[int]Status
}

func NewLines() Lines {
	return Lines{m: map[string]map[int]Status{}}
}

func NewLinesWithCap(cap int) Lines {
	return Lines{m: make(map[string]map[int]Status, cap)}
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

func (l *Lines) All() iter.Seq[LineDetail] {
	return func(yield func(LineDetail) bool) {
		for key, data := range l.m {
			for line, stats := range data {
				if !yield(LineDetail{Key: key, Line: line, Status: stats}) {
					return
				}
			}
		}
	}
}

func (l *Lines) CountAll() int {

	count := 0
	l.ForEach(func(_ string, _ int, _ Status) {
		count++
	})
	return count
}

func (l *Lines) CountByStatus(stat Status) int {
	count := 0
	l.ForEach(func(_ string, _ int, status Status) {
		if status == stat {
			count++
		}
	})
	return count
}

func (l *Lines) GetStatus() LinesStatus {

	cov := l.CountByStatus(Covered)
	unCov := l.CountByStatus(Uncovered)

	total := cov + unCov

	lStatus := LinesStatus{
		Covered:         cov,
		UnCovered:       unCov,
		NotInstrumented: l.CountByStatus(NotInstrumented),
		ChangeEx:        total,
		CoverPercent: func() int {
			if total == 0 || cov == 0 {
				return 0
			}
			return cov * 100 / total
		}(),
	}

	return lStatus
}

func (l *Lines) GetStatusByPackage(pack string) LinesStatus {

	cov := 0
	unCov := 0
	noInst := 0

	l.ForEach(func(name string, line int, status Status) {

		packFromName := filepath.ToSlash(filepath.Dir(name))
		if pack == packFromName || strings.HasPrefix(packFromName, pack+"/") {
			switch status {
			case Covered:
				cov++
			case Uncovered:
				unCov++
			case NotInstrumented:
				noInst++
			}
		}

	})

	chEx := cov + unCov
	stat := LinesStatus{
		Covered:         cov,
		UnCovered:       unCov,
		NotInstrumented: noInst,
		ChangeEx:        chEx,
		CoverPercent: func() int {
			if cov == 0 || chEx == 0 {
				return 0
			}

			return cov * 100 / chEx
		}(),
	}

	return stat
}

func (l *Lines) GetGlobalStatus() GlobalStatus {

	stat := GlobalStatus{
		GStatus: l.GetStatus(),
		ByPackage: func() map[string]LinesStatus {

			res := map[string]LinesStatus{}

			l.ForEach(func(name string, line int, status Status) {
				pack := filepath.ToSlash(filepath.Dir(name))
				_, ok := res[pack]
				if !ok {
					res[pack] = l.GetStatusByPackage(pack)
				}
			})

			return res
		}(),
		Detail: *l,
	}

	return stat
}
