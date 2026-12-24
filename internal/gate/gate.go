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

func IsPassedByPackage(packs map[string]bool) bool {
	for _, val := range packs {
		if !val {
			return false
		}
	}
	return true
}
