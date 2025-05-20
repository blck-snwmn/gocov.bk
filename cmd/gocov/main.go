package main

import (
	"flag"
	"fmt"
	"log"
	"sort"

	"github.com/blck-snwmn/gocov"
)

func main() {
	profile := flag.String("coverprofile", "", "coverage profile file")
	flag.Parse()
	if *profile == "" {
		log.Fatal("coverprofile must be specified")
	}

	cov, err := gocov.DirCoverage(*profile)
	if err != nil {
		log.Fatal(err)
	}

	dirs := make([]string, 0, len(cov))
	for d := range cov {
		dirs = append(dirs, d)
	}
	sort.Strings(dirs)
	for _, d := range dirs {
		fmt.Printf("%s: %.2f%%\n", d, cov[d]*100)
	}
}
