package report

import (
	"bytes"
	"diff-coverage-gate/pkg/result"
	"encoding/json"
	"fmt"
	"log"

	"github.com/alsmola/markdown"
	//"github.com/alsmola/markdown"
)

func MakeTextReport(conc result.Conclusion, globalPercent int) string {

	diffCoverStr := fmt.Sprintf("Diff coverage: %d%% (%v/%v changed executable lines)",
		conc.GStatus.GStatus.CoverPercent, conc.GStatus.GStatus.Covered, conc.GStatus.GStatus.ChangeEx)

	var resultStr string
	if conc.Passed {
		resultStr = "PASS ✅"
	} else {
		resultStr = "FAIL ❌"
	}

	threshold := fmt.Sprintf("Threshold: %d%% - %v", globalPercent, resultStr)

	packStr := ""
	if len(conc.GStatus.ByPackage) > 0 {
		packStr = "Packages:\n"

		for key, value := range conc.GStatus.ByPackage {

			var res string
			check, ok := conc.PackagesPassed[key]
			if !ok {
				res = "↷"
			} else {
				if check {
					res = "✅"
				} else {
					res = "❌"
				}
			}

			newPackStr := fmt.Sprintf("  %v: %d%% (%d/%d) %v\n",
				key, value.CoverPercent, value.Covered, value.ChangeEx, res)

			packStr = fmt.Sprintf("%v%v", packStr, newPackStr)
		}

		packStr = fmt.Sprintf("%v\n", packStr)
	}

	uncoverCount := conc.GStatus.Detail.CountByStatus(result.Uncovered)
	uncoveredLines := ""
	if uncoverCount > 0 {
		uncoveredLines = "Uncovered lines:\n"
		conc.GStatus.Detail.ForEach(func(name string, line int, status result.Status) {
			if status == result.Uncovered {
				uncStr := fmt.Sprintf("  %v:%d\n", name, line)
				uncoveredLines = fmt.Sprintf("%v%v", uncoveredLines, uncStr)
			}
		})
		uncoveredLines = fmt.Sprintf("%v\n", uncoveredLines)
	}

	finalString := fmt.Sprintf("%v\n%v\n", diffCoverStr, threshold)
	if packStr != "" {
		finalString = fmt.Sprintf("%v\n%v\n", finalString, packStr)
	}
	if uncoveredLines != "" {
		finalString = fmt.Sprintf("%v\n%v\n", finalString, uncoveredLines)
	}

	return finalString
}

func MakeJSONReport(conc result.Conclusion, globalPercent int) []byte {

	rep := result.Report{
		Overall:   conc.GStatus.GStatus,
		Passed:    conc.Passed,
		Packages:  make(map[string]any),
		Threshold: globalPercent,
	}

	for key, value := range conc.GStatus.ByPackage {

		passed, ok := conc.PackagesPassed[key]
		if !ok {
			passed = false
		}

		rep.Packages[key] = map[string]any{
			"covered":          value.Covered,
			"uncovered":        value.UnCovered,
			"not_instrumented": value.NotInstrumented,
			"change_ex":        value.ChangeEx,
			"cover_percent":    value.CoverPercent,
			"passed":           passed,
		}

	}
	data, err := json.Marshal(&rep)
	if err != nil {
		log.Fatalf("fail make json report, err:%v", err)
	}

	return data
}

func MakeMDReport(conc result.Conclusion, globalPercent int, packPercent map[string]int) string {

	data := make([]byte, 0)

	buff := bytes.NewBuffer(data)

	var passText string
	if conc.Passed {
		passText = "PASS"
	} else {
		passText = "FAIL"
	}

	text := markdown.NewMarkdown(buff).H2("Diff Coverage Report")

	if len(conc.GStatus.ByPackage) > 0 {
		text.Table(markdown.TableSet{
			Header: []string{"Package", "Coverage", "Threshold", "Status"},
			Rows: func() [][]string {

				arr := make([][]string, 0)

				for key, value := range conc.GStatus.ByPackage {

					newLine := make([]string, 4)

					newLine[0] = key
					newLine[1] = fmt.Sprintf("%d%%", value.CoverPercent)

					th, ok := packPercent[key]
					if !ok {
						th = 0
					}
					newLine[2] = fmt.Sprintf("%d%%", th)

					var symb string
					passed, ok := conc.PackagesPassed[key]
					if !ok {
						symb = "↷"
					} else {
						if passed {
							symb = "✅"
						} else {
							symb = "❌"
						}
					}

					newLine[3] = symb
					arr = append(arr, newLine)
				}

				return arr
			}(),
		})
	}

	text.PlainTextf("%v",
		markdown.Bold(fmt.Sprintf("Overall: %d%% (%d/%d) - %v",
			conc.GStatus.GStatus.CoverPercent, conc.GStatus.GStatus.Covered, conc.GStatus.GStatus.ChangeEx, passText)))

	countUnCover := conc.GStatus.Detail.CountByStatus(result.Uncovered)
	if countUnCover > 0 {
		text.H3("Uncovered Lines").
			BulletList(
				func() []string {
					arr := make([]string, 0, countUnCover)
					conc.GStatus.Detail.ForEach(func(name string, line int, status result.Status) {
						if status == result.Uncovered {
							arr = append(arr, markdown.Code(fmt.Sprintf("%v:%v", name, line)))
						}
					})
					return arr
				}()...,
			)
	}

	return text.String()
}

func MakeMDEmptyDiffReport() string {
	data := make([]byte, 0)

	buff := bytes.NewBuffer(data)

	text := markdown.NewMarkdown(buff).H2("No added and change lines")
	return text.String()
}
