package gate

import "diff-coverage-gate/pkg/result"

func CheckByPercent(globalState result.GlobalStatus, globalPercent int, packPercent map[string]int) result.Conclusion {

	conc := result.Conclusion{
		GStatus: globalState,
		Passed:  globalState.GStatus.CoverPercent >= globalPercent,
		PackagesPassed: func() map[string]bool {

			res := make(map[string]bool)

			for key, data := range globalState.ByPackage {

				percent, ok := packPercent[key]
				if !ok {
					continue
				}
				res[key] = data.CoverPercent >= percent
			}

			return res
		}(),
	}

	return conc
}

func IsPassedByPackage(packs map[string]bool) bool {
	for _, val := range packs {
		if !val {
			return false
		}
	}
	return true
}
