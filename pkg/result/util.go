package result

import (
	"path/filepath"
	"strings"
)

func HasInArray(main string, arr []string) bool {
	for _, val := range arr {
		if strings.Contains(main, val) {
			return true
		}
	}
	return false
}

func HasInGlobArray(main string, arrGlobs []string) (bool, error) {
	for _, val := range arrGlobs {
		matched, err := filepath.Match(val, main)
		if err != nil {
			return false, err
		}

		if matched {
			return true, nil
		}

		if strings.Contains(val, "**") {
			base := filepath.Base(main)
			matched2, err := filepath.Match(val, base)
			if err != nil {
				return false, err
			}
			if matched2 {
				return true, nil
			}
		}
	}

	return false, nil
}
