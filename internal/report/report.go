package report

import (
	"bytes"
	"diff-coverage-gate/pkg/result"
	"log"
	"strconv"
	"strings"

	"github.com/goccy/go-json"

	"github.com/alsmola/markdown"
)

// 120 байт на статику
// 60 байт на одну строку списка
func MakeTextReport(conc result.Conclusion, globalPercent int) string {

	var strBuilder strings.Builder
	countPacks := len(conc.GStatus.ByPackage)
	countUnPack := conc.GStatus.Detail.CountByStatus(result.Uncovered)

	strBuilder.Grow(120 + (countPacks * 60) + (countUnPack * 60))

	var buf [20]byte

	strBuilder.WriteString("Diff coverage: ")
	strBuilder.Write(strconv.AppendInt(buf[:0], int64(conc.GStatus.GStatus.CoverPercent), 10))
	strBuilder.WriteString("% (")
	strBuilder.Write(strconv.AppendInt(buf[:0], int64(conc.GStatus.GStatus.Covered), 10))
	strBuilder.WriteString("/")
	strBuilder.Write(strconv.AppendInt(buf[:0], int64(conc.GStatus.GStatus.ChangeEx), 10))
	strBuilder.WriteString(" changed executable lines)")

	strBuilder.WriteByte('\n')

	strBuilder.WriteString("Threshold: ")
	strBuilder.Write(strconv.AppendInt(buf[:0], int64(globalPercent), 10))
	strBuilder.WriteString("% - ")
	if conc.Passed {
		strBuilder.WriteString("PASS ✅")
	} else {
		strBuilder.WriteString("FAIL ❌")
	}

	strBuilder.WriteByte('\n')

	if countPacks > 0 {

		strBuilder.WriteString("Packages:")
		strBuilder.WriteByte('\n')

		for key, value := range conc.GStatus.ByPackage {

			strBuilder.WriteString("  ")
			strBuilder.WriteString(key)
			strBuilder.WriteString(": ")
			strBuilder.Write(strconv.AppendInt(buf[:0], int64(value.CoverPercent), 10))
			strBuilder.WriteString("% (")
			strBuilder.Write(strconv.AppendInt(buf[:0], int64(value.Covered), 10))
			strBuilder.WriteByte('/')
			strBuilder.Write(strconv.AppendInt(buf[:0], int64(value.ChangeEx), 10))
			strBuilder.WriteString(") ")

			check, ok := conc.PackagesPassed[key]
			if !ok {
				strBuilder.WriteString("↷")
			} else {
				if check {
					strBuilder.WriteString("✅")
				} else {
					strBuilder.WriteString("❌")
				}
			}

			strBuilder.WriteByte('\n')
		}

		strBuilder.WriteByte('\n')
	}

	if countUnPack > 0 {
		strBuilder.WriteString("Uncovered lines:")
		strBuilder.WriteByte('\n')
		for detail := range conc.GStatus.Detail.All() {
			if detail.Status == result.Uncovered {
				strBuilder.WriteString("  ")
				strBuilder.WriteString(detail.Key)
				strBuilder.WriteByte(':')
				strBuilder.Write(strconv.AppendInt(buf[:0], int64(detail.Line), 10))
				strBuilder.WriteByte('\n')
			}
		}
		strBuilder.WriteByte('\n')
	}

	return strBuilder.String()
}

func MakeJSONReport(conc result.Conclusion, globalPercent int) []byte {

	rep := result.Report{
		Overall:   conc.GStatus.GStatus,
		Passed:    conc.Passed,
		Packages:  make(map[string]result.PackReport, len(conc.GStatus.ByPackage)),
		Threshold: globalPercent,
	}

	for key, value := range conc.GStatus.ByPackage {

		rep.Packages[key] = result.NewPackReport(value, conc.PackagesPassed[key])

	}

	data, err := json.Marshal(&rep)
	if err != nil {
		log.Fatalf("fail make json report, err:%v", err)
	}

	return data
}

// 150 статика
// 60 строки
func MakeMDReportub(conc result.Conclusion, globalPercent int, packPercent map[string]int) string {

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
					for detail := range conc.GStatus.Detail.All() {
						if detail.Status == result.Uncovered {
							arr = append(arr, "`"+detail.Key+":"+strconv.Itoa(detail.Line)+"`")
						}
					}
					return arr
				}()...,
			)
	}

	return text.String()
}

func MakeMDReport(conc result.Conclusion, globalPercent int, packPercent map[string]int) string {

	var builder strings.Builder
	countPacks := len(conc.GStatus.ByPackage)
	countUnPack := conc.GStatus.Detail.CountByStatus(result.Uncovered)
	builder.Grow(150 + (countPacks * 60) + (countUnPack * 60))

	var buff [20]byte

	builder.WriteString("## Diff Coverage Report")
	builder.WriteByte('\n')

	if countPacks > 0 {
		builder.WriteString("|Package|Coverage|Threshold|Status|")
		builder.WriteByte('\n')
		builder.WriteString("|---|---|---|---|")
		builder.WriteByte('\n')
		for key, value := range conc.GStatus.ByPackage {

			builder.WriteByte('|')
			builder.WriteString(key)
			builder.WriteByte('|')
			builder.Write(strconv.AppendInt(buff[:0], int64(value.CoverPercent), 10))
			builder.WriteByte('%')
			builder.WriteByte('|')

			th, ok := packPercent[key]
			if !ok {
				th = 0
			}
			builder.Write(strconv.AppendInt(buff[:0], int64(th), 10))
			builder.WriteByte('%')
			builder.WriteByte('|')

			passed, ok := conc.PackagesPassed[key]
			if !ok {
				builder.WriteString("↷")
			} else {
				if passed {
					builder.WriteString("✅")
				} else {
					builder.WriteString("❌")
				}
			}
			builder.WriteByte('|')
			builder.WriteByte('\n')
		}
	}

	builder.WriteString("**Overall: ")
	builder.Write(strconv.AppendInt(buff[:0], int64(conc.GStatus.GStatus.CoverPercent), 10))
	builder.WriteString("% (")
	builder.Write(strconv.AppendInt(buff[:0], int64(conc.GStatus.GStatus.Covered), 10))
	builder.WriteByte('/')
	builder.Write(strconv.AppendInt(buff[:0], int64(conc.GStatus.GStatus.ChangeEx), 10))
	builder.WriteString(") - ")
	if conc.Passed {
		builder.WriteString("PASS")
	} else {
		builder.WriteString("FAIL")
	}
	builder.WriteString("**")
	builder.WriteByte('\n')

	if countUnPack > 0 {

		builder.WriteString("### Uncovered Lines")
		builder.WriteByte('\n')

		for detail := range conc.GStatus.Detail.All() {
			if detail.Status == result.Uncovered {
				builder.WriteString(" - `")
				builder.WriteString(detail.Key)
				builder.WriteByte(':')
				builder.Write(strconv.AppendInt(buff[:0], int64(detail.Line), 10))
				builder.WriteByte('`')
				builder.WriteByte('\n')
			}
		}
	}

	return builder.String()
}

func MakeMDEmptyDiffReport() string {
	data := make([]byte, 0)

	buff := bytes.NewBuffer(data)

	text := markdown.NewMarkdown(buff).H2("No added and change lines")
	return text.String()
}
