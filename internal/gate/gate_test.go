package gate

import (
	"testing"

	"diff-coverage-gate/pkg/result"
)

func TestCheckByPercent(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		globalStatus result.GlobalStatus
		globalPct    int
		packPct      map[string]int
		wantPassed   bool
		wantPkgs     map[string]bool
	}{
		{
			name: "all thresholds met",
			globalStatus: result.GlobalStatus{
				GStatus: result.LinesStatus{
					CoverPercent: 90,
				},
				ByPackage: map[string]result.LinesStatus{
					"internal/domain":   {CoverPercent: 95},
					"internal/handlers": {CoverPercent: 88},
				},
			},
			globalPct: 80,
			packPct: map[string]int{
				"internal/domain":   90,
				"internal/handlers": 85,
			},
			wantPassed: true,
			wantPkgs: map[string]bool{
				"internal/domain":   true,
				"internal/handlers": true,
			},
		},
		{
			name: "global threshold not met",
			globalStatus: result.GlobalStatus{
				GStatus: result.LinesStatus{
					CoverPercent: 70,
				},
				ByPackage: map[string]result.LinesStatus{
					"internal/domain": {CoverPercent: 90},
				},
			},
			globalPct: 80,
			packPct: map[string]int{
				"internal/domain": 85,
			},
			wantPassed: false,
			wantPkgs: map[string]bool{
				"internal/domain": true,
			},
		},
		{
			name: "one package threshold not met",
			globalStatus: result.GlobalStatus{
				GStatus: result.LinesStatus{
					CoverPercent: 85,
				},
				ByPackage: map[string]result.LinesStatus{
					"internal/domain":   {CoverPercent: 90},
					"internal/handlers": {CoverPercent: 60},
				},
			},
			globalPct: 80,
			packPct: map[string]int{
				"internal/domain":   85,
				"internal/handlers": 75,
			},
			wantPassed: true,
			wantPkgs: map[string]bool{
				"internal/domain":   true,
				"internal/handlers": false,
			},
		},
		{
			name: "package not in packPct map — skipped",
			globalStatus: result.GlobalStatus{
				GStatus: result.LinesStatus{
					CoverPercent: 85,
				},
				ByPackage: map[string]result.LinesStatus{
					"internal/domain": {CoverPercent: 90},
				},
			},
			globalPct:  80,
			packPct:    map[string]int{},
			wantPassed: true,
			wantPkgs:   map[string]bool{},
		},
		{
			name: "zero coverage",
			globalStatus: result.GlobalStatus{
				GStatus: result.LinesStatus{
					CoverPercent: 0,
				},
				ByPackage: map[string]result.LinesStatus{
					"internal/domain": {CoverPercent: 0},
				},
			},
			globalPct: 80,
			packPct: map[string]int{
				"internal/domain": 50,
			},
			wantPassed: false,
			wantPkgs: map[string]bool{
				"internal/domain": false,
			},
		},
		{
			name: "exact threshold match",
			globalStatus: result.GlobalStatus{
				GStatus: result.LinesStatus{
					CoverPercent: 80,
				},
				ByPackage: map[string]result.LinesStatus{
					"internal/domain": {CoverPercent: 80},
				},
			},
			globalPct: 80,
			packPct: map[string]int{
				"internal/domain": 80,
			},
			wantPassed: true,
			wantPkgs: map[string]bool{
				"internal/domain": true,
			},
		},
		{
			name: "all thresholds not met",
			globalStatus: result.GlobalStatus{
				GStatus: result.LinesStatus{
					CoverPercent: 50,
				},
				ByPackage: map[string]result.LinesStatus{
					"internal/domain":   {CoverPercent: 40},
					"internal/handlers": {CoverPercent: 30},
				},
			},
			globalPct: 80,
			packPct: map[string]int{
				"internal/domain":   70,
				"internal/handlers": 60,
			},
			wantPassed: false,
			wantPkgs: map[string]bool{
				"internal/domain":   false,
				"internal/handlers": false,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := CheckByPercent(tt.globalStatus, tt.globalPct, tt.packPct)

			if got.Passed != tt.wantPassed {
				t.Errorf("Passed = %v, want %v", got.Passed, tt.wantPassed)
			}

			if len(got.PackagesPassed) != len(tt.wantPkgs) {
				t.Fatalf("PackagesPassed length = %d, want %d\ngot: %v\nwant: %v",
					len(got.PackagesPassed), len(tt.wantPkgs), got.PackagesPassed, tt.wantPkgs)
			}

			for pkg, want := range tt.wantPkgs {
				gotVal, ok := got.PackagesPassed[pkg]
				if !ok {
					t.Errorf("PackagesPassed missing key %q", pkg)
					continue
				}
				if gotVal != want {
					t.Errorf("PackagesPassed[%q] = %v, want %v", pkg, gotVal, want)
				}
			}
		})
	}
}

func TestIsPassedByPackage(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		pack map[string]bool
		want bool
	}{
		{
			name: "all packages passed",
			pack: map[string]bool{
				"internal/domain":   true,
				"internal/handlers": true,
			},
			want: true,
		},
		{
			name: "one package failed",
			pack: map[string]bool{
				"internal/domain":   true,
				"internal/handlers": false,
			},
			want: false,
		},
		{
			name: "all packages failed",
			pack: map[string]bool{
				"internal/domain":   false,
				"internal/handlers": false,
			},
			want: false,
		},
		{
			name: "single package passed",
			pack: map[string]bool{
				"internal/domain": true,
			},
			want: true,
		},
		{
			name: "single package failed",
			pack: map[string]bool{
				"internal/domain": false,
			},
			want: false,
		},
		{
			name: "empty map — all passed",
			pack: map[string]bool{},
			want: true,
		},
		{
			name: "nil map — all passed",
			pack: nil,
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := IsPassedByPackage(tt.pack)

			if got != tt.want {
				t.Errorf("IsPassedByPackage() = %v, want %v", got, tt.want)
			}
		})
	}
}
