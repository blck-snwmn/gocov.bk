package gocov

import (
	"testing"

	"golang.org/x/tools/cover"
)

func TestCoverageByTopDir(t *testing.T) {
	profiles, err := cover.ParseProfiles("testdata/cover.out")
	if err != nil {
		t.Fatal(err)
	}
	cov := coverageByTopDir(profiles, "github.com/blck-snwmn/gocov")
	if len(cov) != 2 {
		t.Fatalf("expected 2 dirs, got %d", len(cov))
	}
	if cov["dir1"] != 0.5 {
		t.Errorf("dir1 expected 0.5 got %v", cov["dir1"])
	}
	if cov["dir2"] != 1.0 {
		t.Errorf("dir2 expected 1.0 got %v", cov["dir2"])
	}
}
