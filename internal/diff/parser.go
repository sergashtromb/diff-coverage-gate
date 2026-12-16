// Файл отвечает за парсинг различий из файлов
package diff

import (
	res "diff-coverage-gate/pkg/result"
	"log"
	"os/exec"
	"strings"

	"github.com/waigani/diffparser"
)

type DiffParser struct{}

func (p *DiffParser) GetDiff() string {
	diff := exec.Command("git", "diff", "-w", "--ignore-blank-lines", "--diff-filter=AM")
	bt, err := diff.Output()
	if err != nil {
		log.Fatalf("error read git diff, err:%v", err)
	}

	return string(bt)
}

func (p *DiffParser) Parse(diff string) (res.Lines, error) {

	if strings.TrimSpace(diff) == "" {
		return res.Lines{}, res.ErrInvalidArgs
	}

	result, err := diffparser.Parse(diff)
	if err != nil {
		log.Printf("fail parse diff, err:%v", err)
		return res.Lines{}, err
	}

	lines := res.Lines{
		Ln: make(map[string][]res.Diap),
	}

	for _, elem := range result.Files {

		if elem.NewName == "" {
			continue
		}

		for _, innerElem := range elem.Hunks {

			diap := 0
			_, ok := lines.Ln[elem.NewName]
			if !ok {
				lines.Ln[elem.NewName] = make([]res.Diap, 0)
			}
			currDiap := res.Diap{}
			for _, changedLine := range innerElem.NewRange.Lines {

				if changedLine.Mode == diffparser.ADDED {
					if diap == 0 {
						diap = changedLine.Number
						currDiap.Start = diap

					} else {
						diap++
					}
				} else {
					if diap != 0 {
						currDiap.End = diap
						lines.Ln[elem.NewName] = append(lines.Ln[elem.NewName], currDiap)
						currDiap = res.Diap{}
						diap = 0
					}
				}
			}

			if diap != 0 {
				currDiap.End = diap
				lines.Ln[elem.NewName] = append(lines.Ln[elem.NewName], currDiap)
			}
		}
	}

	return lines, nil
}
