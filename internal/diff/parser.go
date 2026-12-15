package diff

import (
	"log"
	"os/exec"
)

type Parser struct{}

func (p *Parser) Parse() {

	diff := exec.Command("git", "diff", "--name-status", "--diff-filter=AM")
	_, err := diff.Output()
	if err != nil {
		log.Fatalf("error read git diff, err:%v", err)
	}

}
