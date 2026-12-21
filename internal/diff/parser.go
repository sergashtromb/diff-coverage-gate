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

func (p *DiffParser) GetDiff(branch string) (string, error) {

	args := []string{"diff", "--diff-filter=AM", "-U0"}
	if branch == "" {
		log.Println("fail parse diff main branch in empty")
		return "", res.ErrInvalidArgs
	}

	args = append(args, branch+"...HEAD")

	diff := exec.Command("git", args...)
	bt, err := diff.Output()
	if err != nil {
		log.Printf("error read git diff, err:%v", err)
		return "", err
	}

	return string(bt), nil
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

		if elem.NewName == "" || res.HasInArray(elem.NewName, exPack) {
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

				if !isComm(changedLine.Content) && changedLine.Mode == diffparser.ADDED {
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
