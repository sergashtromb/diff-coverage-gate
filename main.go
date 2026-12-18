package main

import (
	"diff-coverage-gate/internal/cover"
	"diff-coverage-gate/internal/diff"
	"diff-coverage-gate/internal/gate"
	"diff-coverage-gate/internal/matcher"
	"diff-coverage-gate/internal/report"
	"flag"
	"fmt"
	"log"
	"os"
	"time"
)

func main() {

	coverFile := flag.String("cv", "cover.out", "coverage file")
	unicJsonName := flag.Bool("ujson", false, "unic json name")
	threshold := flag.Int("th", 50, "min threshold for pass")
	modeName := flag.String("mn", "", "module name")

	flag.Parse()

	fmt.Printf("DEBUG: modeName=%q coverFile=%q threshold=%d ujson=%v\n",
		*modeName, *coverFile, *threshold, *unicJsonName)

	if *modeName == "" {
		log.Fatalf("md should be input!")
		os.Exit(1)
	}

	coverParser := cover.CoverParser{}

	resCover, err := coverParser.Parse(*coverFile, *modeName)
	if err != nil {
		os.Exit(1)
	}

	diffParser := diff.DiffParser{}
	resDiff, err := diffParser.Parse(diffParser.GetDiff())
	if err != nil {
		os.Exit(1)
	}

	resMatcher := matcher.Match(resDiff, resCover)

	conc := gate.CheckByPercent(resMatcher.GetGlobalStatus(), *threshold, make(map[string]int))

	txtReport := report.MakeTextReport(conc, *threshold)
	mdReport := report.MakeMDReport(conc, *threshold, map[string]int{})
	jsonData := report.MakeJSONReport(conc, *threshold)

	var jsonName string
	if *unicJsonName {
		jsonName = fmt.Sprintf("diff_coverage_gate_%v.json", time.Now().Unix())
	} else {
		jsonName = "diff_coverage_gate.json"
	}

	if err := os.WriteFile(jsonName, jsonData, 0644); err != nil {
		fmt.Printf("fail write json report, err:%v", err)
		os.Exit(1)
	}

	if summaryPath := os.Getenv("GITHUB_STEP_SUMMARY"); summaryPath != "" {
		if err := os.WriteFile(summaryPath, []byte(mdReport), 0644); err != nil {
			fmt.Printf("fail write github summary, err:%v", err)
			os.Exit(1)
		}
	}

	fmt.Printf("%v\n", txtReport)

	if conc.Passed {
		os.Exit(0)
	}

	os.Exit(1)
}
