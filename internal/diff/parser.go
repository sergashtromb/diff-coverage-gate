package diff

import (
	res "diff-coverage-gate/pkg/result"
	"log"
	"os/exec"
	"strings"

	"github.com/waigani/diffparser"
)

type Parser struct{}

func (p *Parser) GetDiff() string {
	diff := exec.Command("git", "diff", "-w", "--ignore-blank-lines", "--diff-filter=AM")
	bt, err := diff.Output()
	if err != nil {
		log.Fatalf("error read git diff, err:%v", err)
	}

	return string(bt)
}

func (p *Parser) Parse(diff string) ([]res.Lines, error) {

	if strings.TrimSpace(diff) == "" {
		return nil, res.ErrInvalidArgs
	}

	result, err := diffparser.Parse(diff)
	if err != nil {
		log.Fatalf("fail parse diff, err:%v", err)
	}

	lines := []res.Lines{}
	for _, elem := range result.Files {
		for _, innerElem := range elem.Hunks {

			line := res.Lines{
				File:      elem.NewName,
				LineStart: innerElem.NewRange.Start,
				LineEnd:   innerElem.NewRange.Start + innerElem.NewRange.Length - 1,
			}

			lines = append(lines, line)
		}
	}

	return lines, nil
}
