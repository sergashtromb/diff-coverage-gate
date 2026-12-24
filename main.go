package main

import (
	"diff-coverage-gate/internal/config"
	"diff-coverage-gate/internal/cover"
	"diff-coverage-gate/internal/diff"
	"diff-coverage-gate/internal/gate"
	"diff-coverage-gate/internal/matcher"
	"diff-coverage-gate/internal/report"
	"diff-coverage-gate/pkg/result"
	"fmt"
	"os"
	"time"
)

func main() {

	config, err := config.Init()
	if err != nil {
		fmt.Printf("fail init config, err:%v", err)
		os.Exit(1)
	}

	coverParser := cover.CoverParser{}

	resCover, err := coverParser.Parse(config.CoverProfile, config.ModulePath, config.ExcludePackages, config.ExcludeFiles, config.ComplRegex)
	if err != nil {
		os.Exit(1)
	}

	diffParser := diff.DiffParser{}
	diff, err := diffParser.GetDiff(config.Base)
	if err != nil {
		if err == result.ErrInvalidArgs {
			os.Exit(0)
		}
		os.Exit(1)
	}

	resDiff, err := diffParser.Parse(diff, config.ExcludePackages, config.ExcludeFiles, config.ComplRegex)
	if err != nil {
		if err == result.ErrInvalidArgs {
			os.Exit(0)
		}
		os.Exit(1)
	}

	if resDiff.CountAll() == 0 {
		if config.GenerateMarkdownSummary {
			mdReport := report.MakeMDEmptyDiffReport()
			if summaryPath := os.Getenv("GITHUB_STEP_SUMMARY"); summaryPath != "" {
				if err := os.WriteFile(summaryPath, []byte(mdReport), 0644); err != nil {
					fmt.Printf("fail write github summary, err:%v", err)
					os.Exit(0)
				}
			}
		}

		fmt.Println("No added and change lines")
		os.Exit(0)
	}

	resMatcher := matcher.Match(resDiff, resCover)

	conc := gate.CheckByPercent(resMatcher.GetGlobalStatus(), int(config.Threshold), config.PackageThresholds)

	txtReport := report.MakeTextReport(conc, int(config.Threshold))

	if config.GenerateJSONReport {

		jsonData := report.MakeJSONReport(conc, int(config.Threshold))

		jsonName := fmt.Sprintf("diff_coverage_gate_%v.json", time.Now().Unix())
		if err := os.WriteFile(jsonName, jsonData, 0644); err != nil {
			fmt.Printf("fail write json report, err:%v", err)
			os.Exit(1)
		}
	}

	if config.GenerateMarkdownSummary {

		mdReport := report.MakeMDReport(conc, int(config.Threshold), config.PackageThresholds)
		if summaryPath := os.Getenv("GITHUB_STEP_SUMMARY"); summaryPath != "" {
			if err := os.WriteFile(summaryPath, []byte(mdReport), 0644); err != nil {
				fmt.Printf("fail write github summary, err:%v", err)
				os.Exit(1)
			}
		}
	}

	fmt.Printf("%v\n", txtReport)

	if conc.Passed {
		if len(config.PackageThresholds) > 0 {
			if gate.IsPassedByPackage(conc.PackagesPassed) {
				os.Exit(0)
			} else {
				os.Exit(1)
			}
		}
		os.Exit(0)
	}

	os.Exit(1)
}
