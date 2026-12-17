package gate

import "diff-coverage-gate/pkg/result"

func CheckByPercent(res result.LinesStatus, percent int) bool {
	return res.CoverPercent > percent
}
