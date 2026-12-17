package matcher

import "diff-coverage-gate/pkg/result"

func Match(diff, cover result.Lines) result.Lines {

	status := result.NewLines()

	diff.ForEach(func(name string, line int, _ result.Status) {
		stat, ok := cover.Get(name, line)
		if !ok {
			status.Add(name, line, result.NotInstrumented)
		} else {
			status.Add(name, line, stat)
		}
	})

	return status
}
