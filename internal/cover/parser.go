// Файл отвечает за парсинг покрытия из файлов
package cover

import (
	"diff-coverage-gate/pkg/result"
	"errors"
	"log"
	"os"
	"regexp"

	"golang.org/x/tools/cover"
)

type CoverParser struct{}

func (cp *CoverParser) Parse(fileName string, modulName string, exPack, exFiles []string, reg map[string]*regexp.Regexp) (result.Lines, error) {

	profiles, err := cover.ParseProfiles(fileName)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			log.Printf("fail parse cover, file not exist %v", fileName)
			return result.Lines{}, err
		}

		log.Printf("fail parse cover, file name %v, err:%v", fileName, err)
		return result.Lines{}, err
	}

	if len(profiles) == 0 {
		log.Printf("fail parse cover, file is empty %v", fileName)
		return result.Lines{}, errors.New("file is empty")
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

// нет алокации
// suff := modulName + "/" вызывает алокацию в куче
// здесь же просто работаем со слайсом и с адресом сущ строки
func getNormalizedName(name, modulName string) string {
	n := len(modulName)
	if len(name) > n && name[n] == '/' && name[:n] == modulName {
		return name[n+1:]
	}
	return name
}
