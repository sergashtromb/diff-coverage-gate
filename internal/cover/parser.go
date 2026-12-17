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

func (cp *CoverParser) Parse(fileName string, modulName string) (result.Lines, error) {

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

		for _, innerElem := range elem.Blocks {
			if innerElem.Count > 0 {

				diap := result.Diap{
					Start: innerElem.StartLine,
					End:   innerElem.EndLine,
				}

				lines.Add(normalizeName, diap)
			}

		}
	}

	return lines, nil
}

func getNormalizedName(name, modulName string) string {
	suff := modulName + "/"
	return strings.TrimPrefix(name, suff)
}
