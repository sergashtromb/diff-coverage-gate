package result

import (
	"path/filepath"
	"regexp"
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

func hasGlobMatch(pattern, name string) (bool, error) {
	return regexp.MatchString(ConvertPattern(pattern), name)
}

func ConvertPattern(pattern string) string {

	regex := "^"
	i := 0
	for i < len(pattern) {
		ch := pattern[i]
		if ch == '*' && i+1 < len(pattern) && pattern[i+1] == '*' {
			regex += ".*"
			i += 2
		} else if ch == '*' {
			regex += "[^/]*"
			i++
		} else if ch == '?' {
			regex += "[^/]"
			i++
		} else if ch == '.' || ch == '[' || ch == ']' || ch == '(' || ch == ')' || ch == '{' || ch == '}' || ch == '+' || ch == '|' || ch == '^' || ch == '$' || ch == '\\' {
			regex += "\\" + string(ch)
			i++
		} else {
			regex += string(ch)
			i++
		}
	}
	regex += "$"

	return regex
}

func HasInGlobArray(main string, arrGlobs []string) (bool, error) {
	for _, val := range arrGlobs {
		matched, err := hasGlobMatch(val, main)
		if err != nil {
			return false, err
		}

		if matched {
			return true, nil
		}

		// Если паттерн содержит ** и не совпало с полным путём,
		// пробуем совпадение по basename (убираем **/ из начала)
		if strings.Contains(val, "**") {
			base := filepath.Base(main)
			basenamePattern := strings.TrimPrefix(val, "**/")
			matched2, err := hasGlobMatch(basenamePattern, base)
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

func HasInRegex(main string, arrGlobs []string, regex map[string]*regexp.Regexp) (bool, error) {
	for _, val := range arrGlobs {

		reg, ok := regex[val]
		if ok && reg != nil {
			if reg.MatchString(main) {
				return true, nil
			}
		}

		// Если паттерн содержит ** и не совпало с полным путём,
		// пробуем совпадение по basename (убираем **/ из начала)
		if strings.Contains(val, "**") {
			base := filepath.Base(main)
			basenamePattern := strings.TrimPrefix(val, "**/")
			newreg, ok := regex[basenamePattern]
			if ok && newreg != nil {
				if newreg.MatchString(base) {
					return true, nil
				}
			}
			//matched2, err := hasGlobMatch(basenamePattern, base)
			//if err != nil {
			//	return false, err
			//}
			//if matched2 {
			//	return true, nil
			//}
		}
	}

	return false, nil
}
