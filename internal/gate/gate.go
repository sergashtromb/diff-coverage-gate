package gate

import "diff-coverage-gate/pkg/result"

func CheckByPercent(globalState result.GlobalStatus, globalPercent int, packPercent map[string]int) result.Conclusion {

	res := make(map[string]bool, min(len(packPercent), len(globalState.ByPackage)))

	for key, data := range globalState.ByPackage {

		percent, ok := packPercent[key]
		if !ok {
			continue
		}
		res[key] = data.CoverPercent > (percent - 1)
	}

	return result.Conclusion{
		GStatus:        globalState,
		Passed:         globalState.GStatus.CoverPercent >= globalPercent,
		PackagesPassed: res,
	}
}

func CheckByPercentb(globalState result.GlobalStatus, globalPercent int, packPercent map[string]int) result.Conclusion {
	var res map[string]bool

	if len(packPercent) > 0 && len(globalState.ByPackage) > 0 {
		// Преаллокация по минимальному из размеров двух мап
		res = make(map[string]bool, min(len(packPercent), len(globalState.ByPackage)))

		// Итерируемся по меньшей мапе, а ищем в большей
		if len(packPercent) <= len(globalState.ByPackage) {
			for key, percent := range packPercent {
				if data, ok := globalState.ByPackage[key]; ok {
					res[key] = data.CoverPercent >= percent
				}
			}
		} else {
			for key, data := range globalState.ByPackage {
				if percent, ok := packPercent[key]; ok {
					res[key] = data.CoverPercent >= percent
				}
			}
		}
	}

	return result.Conclusion{
		GStatus:        globalState,
		Passed:         globalState.GStatus.CoverPercent >= globalPercent,
		PackagesPassed: res,
	}
}

func IsPassedByPackage(packs map[string]bool) bool {
	for _, val := range packs {
		if !val {
			return false
		}
	}
	return true
}
