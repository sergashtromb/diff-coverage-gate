// Файл отвечает за парсинг покрытия из файлов
package cover

import (
	"diff-coverage-gate/pkg/result"
	"log"
	"os"
	"strings"

	"golang.org/x/tools/cover"
)

type CoverParser struct{}

func (cp *CoverParser) Parse(fileName string, modulName string) ([]result.Lines, error) {

	info, err := os.Stat(fileName)
	if err != nil {
		log.Printf("fail parse cover, file name %v, err:%v", fileName, err)
		return nil, err
	}
	if info.Size() == 0 {
		log.Printf("fail parse cover file empty, file name %v", fileName)
		return nil, result.ErrNoData
	}

	profiles, err := cover.ParseProfiles(fileName)
	if err != nil {
		log.Printf("fail parse cover, file name %v, err:%v", fileName, err)
		return nil, err
	}

	lines := make([]result.Lines, 0)

	for _, elem := range profiles {
		line := result.Lines{
			File: getNormalizedName(elem.FileName, modulName),
		}

		for _, innerElem := range elem.Blocks {
			if innerElem.Count > 0 {

				line.LineStart = innerElem.StartLine
				line.LineEnd = innerElem.EndLine

				lines = append(lines, line)

				line = result.Lines{
					File: getNormalizedName(elem.FileName, modulName),
				}
			}

		}
	}

	return lines, nil
}

func getNormalizedName(name, modulName string) string {
	suff := modulName + "/"
	return strings.TrimPrefix(name, suff)
}
