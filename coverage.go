package gocov

import (
	"bufio"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/tools/cover"
)

// DirCoverage reads a coverage profile file and returns the coverage ratio per top-level directory.
// The module path is derived from go.mod in the current directory.
func DirCoverage(profilePath string) (map[string]float64, error) {
	profiles, err := cover.ParseProfiles(profilePath)
	if err != nil {
		return nil, err
	}

	modPath, err := modulePath()
	if err != nil {
		return nil, err
	}

	return coverageByTopDir(profiles, modPath), nil
}

// coverageByTopDir calculates coverage ratio per top level directory using module path.
func coverageByTopDir(profiles []*cover.Profile, modPath string) map[string]float64 {
	total := map[string]int{}
	covered := map[string]int{}

	for _, p := range profiles {
		dir := topDir(p.FileName, modPath)
		for _, b := range p.Blocks {
			total[dir] += b.NumStmt
			if b.Count > 0 {
				covered[dir] += b.NumStmt
			}
		}
	}

	result := make(map[string]float64, len(total))
	for dir, t := range total {
		if t == 0 {
			result[dir] = 0
		} else {
			result[dir] = float64(covered[dir]) / float64(t)
		}
	}
	return result
}

// topDir returns the first directory component after the module path.
func topDir(path, modPath string) string {
	path = filepath.ToSlash(path)
	if modPath != "" && strings.HasPrefix(path, modPath+"/") {
		path = strings.TrimPrefix(path, modPath+"/")
	}
	if strings.HasPrefix(path, "./") {
		path = path[2:]
	}
	if i := strings.Index(path, "/"); i >= 0 {
		return path[:i]
	}
	return path
}

// modulePath extracts the module path from go.mod in the current directory.
func modulePath() (string, error) {
	f, err := os.Open("go.mod")
	if err != nil {
		return "", err
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) >= 2 && fields[0] == "module" {
			return fields[1], nil
		}
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}
	return "", errors.New("module path not found")
}
