package gocov_test

import (
	"os/exec"
	"strings"
	"testing"
)

func TestCLI(t *testing.T) {
	cmd := exec.Command("go", "run", "./cmd/gocov", "-coverprofile=testdata/cover.out")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("command failed: %v\n%s", err, out)
	}
	got := strings.TrimSpace(string(out))
	expected := "dir1: 50.00%\ndir2: 100.00%"
	if got != expected {
		t.Fatalf("unexpected output: %q", got)
	}
}
