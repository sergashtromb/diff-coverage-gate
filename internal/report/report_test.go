package report

import (
	"diff-coverage-gate/pkg/result"
	"encoding/json"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

func TestMakeTextReport(t *testing.T) {
	// Подготавливаем детализацию строк для первого кейса (как на скриншоте)
	linesWithUncovered := result.NewLines()
	linesWithUncovered.Add("internal/domain/user.go", 10, result.Covered)
	linesWithUncovered.Add("internal/infrastructure/db.go", 45, result.Uncovered)
	linesWithUncovered.Add("internal/infrastructure/cache.go", 102, result.Uncovered)
	linesWithUncovered.Add("internal/infrastructure/cache.go", 103, result.NotInstrumented)

	// Детализация без непокрытых строк
	allCoveredLines := result.NewLines()
	allCoveredLines.Add("internal/domain/user.go", 10, result.Covered)

	tests := []struct {
		name           string
		conc           result.Conclusion
		threshold      int
		wantSubstrings []string
		wantNotContain []string
	}{
		{
			name: "pass with packages and uncovered lines (like screenshot)",
			conc: result.Conclusion{
				GStatus: result.GlobalStatus{
					GStatus: result.LinesStatus{
						Covered:      28,
						UnCovered:    6,
						ChangeEx:     34,
						CoverPercent: 82,
					},
					ByPackage: map[string]result.LinesStatus{
						"internal/domain": {
							Covered:      15,
							UnCovered:    2,
							ChangeEx:     17,
							CoverPercent: 88,
						},
						"internal/infrastructure": {
							Covered:      13,
							UnCovered:    4,
							ChangeEx:     17,
							CoverPercent: 76,
						},
					},
					Detail: linesWithUncovered,
				},
				Passed: true,
				PackagesPassed: map[string]bool{
					"internal/domain":         true,
					"internal/infrastructure": false,
				},
			},
			threshold: 80,
			wantSubstrings: []string{
				"Diff coverage: 82% (28/34 changed executable lines)",
				"Threshold: 80% - PASS",
				"Packages:",
				"  internal/domain: 88% (15/17) ✅",
				"  internal/infrastructure: 76% (13/17) ❌",
				"Uncovered lines:",
				"  internal/infrastructure/db.go:45",
				"  internal/infrastructure/cache.go:102",
			},
			wantNotContain: []string{
				"internal/domain/user.go:10",
				"internal/infrastructure/cache.go:103",
			},
		},
		{
			name: "pass all covered — no uncovered lines section",
			conc: result.Conclusion{
				GStatus: result.GlobalStatus{
					GStatus: result.LinesStatus{
						Covered:      10,
						UnCovered:    0,
						ChangeEx:     10,
						CoverPercent: 100,
					},
					ByPackage: map[string]result.LinesStatus{
						"internal/domain": {
							Covered:      10,
							UnCovered:    0,
							ChangeEx:     10,
							CoverPercent: 100,
						},
					},
					Detail: allCoveredLines,
				},
				Passed: true,
				PackagesPassed: map[string]bool{
					"internal/domain": true,
				},
			},
			threshold: 80,
			wantSubstrings: []string{
				"Diff coverage: 100% (10/10 changed executable lines)",
				"Threshold: 80% - PASS",
				"Packages:",
				"  internal/domain: 100% (10/10) ✅",
			},
			wantNotContain: []string{
				"❌",
				"Uncovered lines:",
			},
		},
		{
			name: "fail with no packages",
			conc: result.Conclusion{
				GStatus: result.GlobalStatus{
					GStatus: result.LinesStatus{
						Covered:      0,
						UnCovered:    5,
						ChangeEx:     5,
						CoverPercent: 0,
					},
					ByPackage: map[string]result.LinesStatus{},
					Detail:    result.NewLines(),
				},
				Passed:         false,
				PackagesPassed: map[string]bool{},
			},
			threshold: 80,
			wantSubstrings: []string{
				"Diff coverage: 0% (0/5 changed executable lines)",
				"Threshold: 80% - FAIL",
			},
			wantNotContain: []string{"✅"},
		},
		{
			name: "empty diff — no changed lines",
			conc: result.Conclusion{
				GStatus: result.GlobalStatus{
					GStatus: result.LinesStatus{
						Covered:      0,
						UnCovered:    0,
						ChangeEx:     0,
						CoverPercent: 0,
					},
					ByPackage: map[string]result.LinesStatus{},
					Detail:    result.NewLines(),
				},
				Passed:         true,
				PackagesPassed: map[string]bool{},
			},
			threshold: 80,
			wantSubstrings: []string{
				"Diff coverage: 0% (0/0 changed executable lines)",
				"Threshold: 80% - PASS",
			},
			wantNotContain: []string{
				"Uncovered lines:",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MakeTextReport(tt.conc, tt.threshold)

			for _, want := range tt.wantSubstrings {
				if !strings.Contains(got, want) {
					t.Errorf("report missing substring %q\ngot:\n%s", want, got)
				}
			}

			for _, dontWant := range tt.wantNotContain {
				if strings.Contains(got, dontWant) {
					t.Errorf("report contains forbidden substring %q\ngot:\n%s", dontWant, got)
				}
			}
		})
	}
}

func TestMakeJSONReport(t *testing.T) {
	tests := []struct {
		name      string
		conc      result.Conclusion
		threshold int
		wantJSON  string
	}{
		{
			name: "pass with packages (like screenshot in snake_case)",
			conc: result.Conclusion{
				GStatus: result.GlobalStatus{
					GStatus: result.LinesStatus{
						Covered:         28,
						UnCovered:       6,
						NotInstrumented: 4,
						ChangeEx:        34,
						CoverPercent:    82,
					},
					ByPackage: map[string]result.LinesStatus{
						"internal/domain": {
							Covered:         15,
							UnCovered:       2,
							NotInstrumented: 1,
							ChangeEx:        17,
							CoverPercent:    88,
						},
						"internal/infrastructure": {
							Covered:         13,
							UnCovered:       4,
							NotInstrumented: 3,
							ChangeEx:        17,
							CoverPercent:    76,
						},
					},
				},
				Passed: true,
				PackagesPassed: map[string]bool{
					"internal/domain":         true,
					"internal/infrastructure": false,
				},
			},
			threshold: 80,
			wantJSON: `{
				"overall": {
					"covered": 28,
					"uncovered": 6,
					"not_instrumented": 4,
					"change_ex": 34,
					"cover_percent": 82
				},
				"packages": {
					"internal/domain": {
						"covered": 15,
						"uncovered": 2,
						"not_instrumented": 1,
						"change_ex": 17,
						"cover_percent": 88,
						"passed": true
					},
					"internal/infrastructure": {
						"covered": 13,
						"uncovered": 4,
						"not_instrumented": 3,
						"change_ex": 17,
						"cover_percent": 76,
						"passed": false
					}
				},
				"threshold": 80,
				"passed": true
			}`,
		},
		{
			name: "package missing in PackagesPassed defaults to false",
			conc: result.Conclusion{
				GStatus: result.GlobalStatus{
					GStatus: result.LinesStatus{
						Covered:      5,
						UnCovered:    0,
						ChangeEx:     5,
						CoverPercent: 100,
					},
					ByPackage: map[string]result.LinesStatus{
						"pkg/util": {
							Covered:      5,
							UnCovered:    0,
							ChangeEx:     5,
							CoverPercent: 100,
						},
					},
				},
				Passed:         true,
				PackagesPassed: map[string]bool{},
			},
			threshold: 80,
			wantJSON: `{
				"overall": {
					"covered": 5,
					"uncovered": 0,
					"not_instrumented": 0,
					"change_ex": 5,
					"cover_percent": 100
				},
				"packages": {
					"pkg/util": {
						"covered": 5,
						"uncovered": 0,
						"not_instrumented": 0,
						"change_ex": 5,
						"cover_percent": 100,
						"passed": false
					}
				},
				"threshold": 80,
				"passed": true
			}`,
		},
		{
			name: "empty packages",
			conc: result.Conclusion{
				GStatus: result.GlobalStatus{
					GStatus:   result.LinesStatus{},
					ByPackage: map[string]result.LinesStatus{},
				},
				Passed:         false,
				PackagesPassed: map[string]bool{},
			},
			threshold: 80,
			wantJSON: `{
				"overall": {
					"covered": 0,
					"uncovered": 0,
					"not_instrumented": 0,
					"change_ex": 0,
					"cover_percent": 0
				},
				"packages": {},
				"threshold": 80,
				"passed": false
			}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotBytes := MakeJSONReport(tt.conc, tt.threshold)

			var gotMap, wantMap map[string]any
			if err := json.Unmarshal(gotBytes, &gotMap); err != nil {
				t.Fatalf("failed to unmarshal got JSON: %v\nraw: %s", err, string(gotBytes))
			}
			if err := json.Unmarshal([]byte(tt.wantJSON), &wantMap); err != nil {
				t.Fatalf("failed to unmarshal want JSON: %v", err)
			}

			if !reflect.DeepEqual(gotMap, wantMap) {
				t.Errorf("JSON mismatch:\ngot:  %s\nwant: %s", string(gotBytes), tt.wantJSON)
			}
		})
	}
}

var (
	reMultiSpaces = regexp.MustCompile(`[ \t]+`)
	reTableSep    = regexp.MustCompile(`^\|\s*-+\s*(\|\s*-+\s*)+\|$`)
)

// normalizeMD приводит текст к нижнему регистру, убирает лишние пробелы
// вокруг разделителей '|' и нормализует разделитель заголовка таблицы.
func normalizeMD(s string) string {
	lines := strings.Split(strings.ToLower(s), "\n")
	for i, line := range lines {
		line = strings.TrimSpace(line)
		line = reMultiSpaces.ReplaceAllString(line, " ")
		line = strings.ReplaceAll(line, " |", "|")
		line = strings.ReplaceAll(line, "| ", "|")

		if reTableSep.MatchString(line) {
			cols := strings.Count(line, "|") - 1
			line = "|" + strings.Repeat("---|", cols)
		}
		lines[i] = line
	}
	return strings.Join(lines, "\n")
}

func TestMakeMDReport(t *testing.T) {
	linesWithUncovered := result.NewLines()
	linesWithUncovered.Add("internal/domain/user.go", 10, result.Covered)
	linesWithUncovered.Add("internal/infrastructure/db.go", 45, result.Uncovered)
	linesWithUncovered.Add("internal/infrastructure/cache.go", 102, result.Uncovered)
	linesWithUncovered.Add("internal/infrastructure/cache.go", 103, result.NotInstrumented)

	allCoveredLines := result.NewLines()
	allCoveredLines.Add("internal/domain/user.go", 10, result.Covered)

	tests := []struct {
		name           string
		conc           result.Conclusion
		threshold      int
		packPercent    map[string]int
		wantSubstrings []string
		wantNotContain []string
	}{
		{
			name: "pass with packages and uncovered lines (like screenshot)",
			conc: result.Conclusion{
				GStatus: result.GlobalStatus{
					GStatus: result.LinesStatus{
						Covered:      28,
						UnCovered:    6,
						ChangeEx:     34,
						CoverPercent: 82,
					},
					ByPackage: map[string]result.LinesStatus{
						"internal/domain": {
							Covered:      15,
							UnCovered:    2,
							ChangeEx:     17,
							CoverPercent: 88,
						},
						"internal/infrastructure": {
							Covered:      13,
							UnCovered:    4,
							ChangeEx:     17,
							CoverPercent: 76,
						},
					},
					Detail: linesWithUncovered,
				},
				Passed: true,
				PackagesPassed: map[string]bool{
					"internal/domain":         true,
					"internal/infrastructure": false,
				},
			},
			threshold: 80,
			packPercent: map[string]int{
				"internal/domain":         80,
				"internal/infrastructure": 80,
			},
			wantSubstrings: []string{
				"## Diff Coverage Report",
				"| Package | Coverage | Threshold | Status |",
				"|---------|----------|-----------|--------|",
				"| internal/domain | 88% | 80% | ✅ |",
				"| internal/infrastructure | 76% | 80% | ❌ |",
				"**Overall: 82% (28/34) - PASS**",
				"### Uncovered Lines",
				"- `internal/infrastructure/db.go:45`",
				"- `internal/infrastructure/cache.go:102`",
			},
			wantNotContain: []string{
				"internal/domain/user.go:10",
				"internal/infrastructure/cache.go:103",
			},
		},
		{
			name: "custom thresholds per package",
			conc: result.Conclusion{
				GStatus: result.GlobalStatus{
					GStatus: result.LinesStatus{
						Covered:      16,
						UnCovered:    4,
						ChangeEx:     20,
						CoverPercent: 80,
					},
					ByPackage: map[string]result.LinesStatus{
						"internal/domain": {
							Covered:      9,
							UnCovered:    1,
							ChangeEx:     10,
							CoverPercent: 90,
						},
						"internal/infrastructure": {
							Covered:      7,
							UnCovered:    3,
							ChangeEx:     10,
							CoverPercent: 70,
						},
					},
					Detail: allCoveredLines,
				},
				Passed: true,
				PackagesPassed: map[string]bool{
					"internal/domain":         false, // 90% < 95%
					"internal/infrastructure": true,  // 70% >= 60%
				},
			},
			threshold: 80,
			packPercent: map[string]int{
				"internal/domain":         95,
				"internal/infrastructure": 60,
			},
			wantSubstrings: []string{
				"| internal/domain | 90% | 95% | ❌ |",
				"| internal/infrastructure | 70% | 60% | ✅ |",
				"**Overall: 80% (16/20) - PASS**",
			},
		},
		{
			name: "pass all covered — no uncovered lines section",
			conc: result.Conclusion{
				GStatus: result.GlobalStatus{
					GStatus: result.LinesStatus{
						Covered:      10,
						UnCovered:    0,
						ChangeEx:     10,
						CoverPercent: 100,
					},
					ByPackage: map[string]result.LinesStatus{
						"internal/domain": {
							Covered:      10,
							UnCovered:    0,
							ChangeEx:     10,
							CoverPercent: 100,
						},
					},
					Detail: allCoveredLines,
				},
				Passed: true,
				PackagesPassed: map[string]bool{
					"internal/domain": true,
				},
			},
			threshold: 80,
			packPercent: map[string]int{
				"internal/domain": 85,
			},
			wantSubstrings: []string{
				"## Diff Coverage Report",
				"| Package | Coverage | Threshold | Status |",
				"| internal/domain | 100% | 85% | ✅ |",
				"**Overall: 100% (10/10) - PASS**",
			},
			wantNotContain: []string{
				"❌",
				"### Uncovered Lines",
			},
		},
		{
			name: "fail with no packages",
			conc: result.Conclusion{
				GStatus: result.GlobalStatus{
					GStatus: result.LinesStatus{
						Covered:      0,
						UnCovered:    5,
						ChangeEx:     5,
						CoverPercent: 0,
					},
					ByPackage: map[string]result.LinesStatus{},
					Detail:    result.NewLines(),
				},
				Passed:         false,
				PackagesPassed: map[string]bool{},
			},
			threshold:   80,
			packPercent: map[string]int{},
			wantSubstrings: []string{
				"## Diff Coverage Report",
				"**Overall: 0% (0/5) - FAIL**",
			},
			wantNotContain: []string{
				"✅",
				"| Package |",
				"### Uncovered Lines",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rawGot := MakeMDReport(tt.conc, tt.threshold, tt.packPercent)
			got := normalizeMD(rawGot)

			for _, want := range tt.wantSubstrings {
				normWant := normalizeMD(want)
				if !strings.Contains(got, normWant) {
					t.Errorf("MD report missing substring %q\ngot:\n%s", want, rawGot)
				}
			}

			for _, dontWant := range tt.wantNotContain {
				normDontWant := normalizeMD(dontWant)
				if strings.Contains(got, normDontWant) {
					t.Errorf("MD report contains forbidden substring %q\ngot:\n%s", dontWant, rawGot)
				}
			}
		})
	}
}
