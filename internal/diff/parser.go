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

func (p *DiffParser) Parse(diff string, exPack, exFiles []string) (res.Lines, error) {

	if strings.TrimSpace(diff) == "" {
		log.Println("fail parse diff, diff is empty")
		return res.Lines{}, res.ErrInvalidArgs
	}

	result, err := diffparser.Parse(diff)
	if err != nil {
		log.Printf("fail parse diff, err:%v", err)
		return res.Lines{}, err
	}

	lines := res.NewLines()
	for _, elem := range result.Files {

		if elem.NewName == "" {
			continue
		}

		if res.HasInArray(elem.NewName, exPack) {
			continue
		}

		if has, err := res.HasInGlobArray(elem.NewName, exFiles); err != nil {
			log.Printf("fail parse diff, err:%v", err)
			return res.Lines{}, err
		} else {
			if has {
				continue
			}
		}

		for _, innerElem := range elem.Hunks {

			for _, changedLine := range innerElem.NewRange.Lines {

				if isComm(changedLine.Content) {
					continue
				}

				if changedLine.Mode == diffparser.ADDED {
					lines.AddSE(elem.NewName, changedLine.Number)
				}
			}
		}
	}

	return lines, nil
}

func isComm(line string) bool {
	n_line := strings.TrimSpace(line)
	return strings.HasPrefix(n_line, "//")
}

func hasInArray(main string, arr []string) bool {
	for _, val := range arr {
		if strings.Contains(main, val) {
			return true
		}
	}
	return false
}
