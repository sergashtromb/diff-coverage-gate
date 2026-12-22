// Файл отвечает за парсинг различий из файлов
package diff

import (
	res "diff-coverage-gate/pkg/result"
	"log"
	"os/exec"
	"regexp"
	"strings"

	"github.com/sergashtromb/diffparser-optimazed"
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

func (p *DiffParser) Parse(diff string, exPack, exFiles []string, regs map[string]*regexp.Regexp) (res.Lines, error) {

	if strings.TrimSpace(diff) == "" {
		log.Println("fail parse diff, diff is empty")
		return res.Lines{}, res.ErrInvalidArgs
	}

	result, err := diffparser.ParseOnlyNew(diff)
	if err != nil {
		log.Printf("fail parse diff, err:%v", err)
		return res.Lines{}, err
	}

	lines := res.NewLines()
	for _, elem := range result.Files {

		if elem.NewName == "" || !strings.HasSuffix(elem.NewName, ".go") || res.HasInArray(elem.NewName, exPack) {
			continue
		}

		if has, err := res.HasInRegex(elem.NewName, exFiles, regs); err != nil {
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
