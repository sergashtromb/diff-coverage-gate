package report

import (
	"bytes"
	"diff-coverage-gate/pkg/result"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/alsmola/markdown"
)

// 120 байт на статику
// 60 байт на одну строку списка
func MakeTextReportub(conc result.Conclusion, globalPercent int) string {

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

func MakeTextReport(conc result.Conclusion, globalPercent int) string {

	var strBuilder strings.Builder
	countPacks := len(conc.GStatus.ByPackage)
	countUnPack := conc.GStatus.Detail.CountByStatus(result.Uncovered)
	strBuilder.Grow(120 + (countPacks * 60) + (countUnPack * 60))

	fmt.Fprintf(&strBuilder, "Diff coverage: %d%% (%v/%v changed executable lines)",
		conc.GStatus.GStatus.CoverPercent, conc.GStatus.GStatus.Covered, conc.GStatus.GStatus.ChangeEx)

	strBuilder.WriteByte('\n')

	var resultStr string
	if conc.Passed {
		resultStr = "PASS ✅"
	} else {
		resultStr = "FAIL ❌"
	}

	fmt.Fprintf(&strBuilder, "Threshold: %d%% - %v", globalPercent, resultStr)
	strBuilder.WriteByte('\n')

	if countPacks > 0 {

		strBuilder.WriteString("Packages:")
		strBuilder.WriteByte('\n')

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

			fmt.Fprintf(&strBuilder, "  %v: %d%% (%d/%d) %v",
				key, value.CoverPercent, value.Covered, value.ChangeEx, res)
			strBuilder.WriteByte('\n')
		}

		strBuilder.WriteByte('\n')
	}

	if countUnPack > 0 {
		strBuilder.WriteString("Uncovered lines:")
		strBuilder.WriteByte('\n')
		conc.GStatus.Detail.ForEach(func(name string, line int, status result.Status) {
			if status == result.Uncovered {
				fmt.Fprintf(&strBuilder, "  %v:%d", name, line)
				strBuilder.WriteByte('\n')
			}
		})
		strBuilder.WriteByte('\n')
	}

	return strBuilder.String()
}

func MakeJSONReport(conc result.Conclusion, globalPercent int) []byte {

	rep := result.Report{
		Overall:   conc.GStatus.GStatus,
		Passed:    conc.Passed,
		Packages:  make(map[string]result.PackReport),
		Threshold: globalPercent,
	}

	for key, value := range conc.GStatus.ByPackage {

		passed, _ := conc.PackagesPassed[key]
		rep.Packages[key] = result.NewPackReport(value, passed)

	}

	data, err := json.Marshal(&rep)
	if err != nil {
		log.Fatalf("fail make json report, err:%v", err)
	}

	return data
}

func MakeMDReportub(conc result.Conclusion, globalPercent int, packPercent map[string]int) string {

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

// 150 статика
// 60 строки
func MakeMDReport(conc result.Conclusion, globalPercent int, packPercent map[string]int) string {

	var buff bytes.Buffer
	countPacks := len(conc.GStatus.ByPackage)
	countUnPack := conc.GStatus.Detail.CountByStatus(result.Uncovered)
	buff.Grow(150 + (countPacks * 60) + (countUnPack * 60))

	var passText string
	if conc.Passed {
		passText = "PASS"
	} else {
		passText = "FAIL"
	}

	text := markdown.NewMarkdown(&buff).H2("Diff Coverage Report")

	if countPacks > 0 {
		text.Table(markdown.TableSet{
			Header: []string{"Package", "Coverage", "Threshold", "Status"},
			Rows: func() [][]string {

				arr := make([][]string, 0, len(conc.GStatus.ByPackage))

				for key, value := range conc.GStatus.ByPackage {

					newLine := make([]string, 4)

					newLine[0] = key
					newLine[1] = strconv.Itoa(value.CoverPercent) + "%"

					th, ok := packPercent[key]
					if !ok {
						th = 0
					}

					newLine[2] = strconv.Itoa(th) + "%"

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

	var line strings.Builder
	line.Grow(40)
	line.WriteString("**Overall: ")
	line.WriteString(strconv.Itoa(conc.GStatus.GStatus.CoverPercent))
	line.WriteString("% (")
	line.WriteString(strconv.Itoa(conc.GStatus.GStatus.Covered))
	line.WriteByte('/')
	line.WriteString(strconv.Itoa(conc.GStatus.GStatus.ChangeEx))
	line.WriteString(") - ")
	line.WriteString(passText)
	line.WriteString("**")

	text.PlainText(line.String())

	if countUnPack > 0 {
		text.H3("Uncovered Lines").
			BulletList(
				func() []string {
					arr := make([]string, 0, countUnPack)
					conc.GStatus.Detail.ForEach(func(name string, line int, status result.Status) {
						if status == result.Uncovered {
							arr = append(arr, "`"+name+":"+strconv.Itoa(line)+"`")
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
