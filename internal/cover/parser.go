// Файл отвечает за парсинг покрытия из файлов
package cover

import (
	"diff-coverage-gate/pkg/result"
	"log"
	"os"
	"regexp"
	"strings"

	"golang.org/x/tools/cover"
)

type CoverParser struct{}

func (cp *CoverParser) Parse(fileName string, modulName string, exPack, exFiles []string, reg map[string]*regexp.Regexp) (result.Lines, error) {

	info, err := os.Stat(fileName)
	if err != nil {
		log.Printf("fail parse cover, file name %v, err:%v", fileName, err)
		return result.Lines{}, err
	}
	if info.Size() == 0 {
		log.Printf("fail parse cover file empty, file name %v", fileName)
		return result.Lines{}, result.ErrNoData
	}

	profiles, err := cover.ParseProfiles(fileName)
	if err != nil {
		log.Printf("fail parse cover, file name %v, err:%v", fileName, err)
		return result.Lines{}, err
	}

	lines := result.NewLines()

	for _, elem := range profiles {

		normalizeName := getNormalizedName(elem.FileName, modulName)

		if result.HasInArray(normalizeName, exPack) {
			continue
		}

		if has, err := result.HasInRegex(normalizeName, exFiles, reg); err != nil {
			log.Printf("fail parse cover, uncorrect glob pattern, err:%v", err)
			return result.Lines{}, err
		} else {
			if has {
				continue
			}
		}

		for _, innerElem := range elem.Blocks {
			status := result.Empty

			if innerElem.Count > 0 {
				status = result.Covered
			} else {
				status = result.Uncovered
			}

			for i := innerElem.StartLine; i <= innerElem.EndLine; i++ {
				lines.Add(normalizeName, i, status)
			}
		}
	}

	return lines, nil
}

func getNormalizedName(name, modulName string) string {
	suff := modulName + "/"
	return strings.TrimPrefix(name, suff)
}
