// Command verify tests the compiled sing-box rule-sets against the known
// answers in data/canaries.txt, using sing-box itself. cmd/build writes the
// checks to out/checks.json; CI runs this after scripts/compile-tree.sh.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

type check struct {
	File  string `json:"file"` // rule-set name, e.g. geosite-ir
	Q     string `json:"q"`
	Match bool   `json:"match"`
}

func main() {
	checksPath := flag.String("checks", "out/checks.json", "checks written by cmd/build")
	srsDir := flag.String("srs", "out/tree/sing-box", "compiled sing-box rule-sets (geosite/, geoip/)")
	flag.Parse()
	log.SetFlags(0)

	b, err := os.ReadFile(*checksPath)
	if err != nil {
		log.Fatalf("::error::%v", err)
	}
	var checks []check
	if err := json.Unmarshal(b, &checks); err != nil {
		log.Fatalf("::error::%s: %v", *checksPath, err)
	}
	if len(checks) == 0 {
		log.Fatalf("::error::%s has no checks", *checksPath)
	}
	bad := checkSRS(*srsDir, checks)
	log.Printf("verify: %d rule-set checks, %d failed", len(checks), len(bad))
	for _, m := range bad {
		log.Printf("::error::%s", m)
	}
	if len(bad) > 0 {
		os.Exit(1)
	}
}

func want(match bool) string {
	if match {
		return "should match"
	}
	return "should not match"
}

// checkSRS asks sing-box whether each .srs file matches its query.
func checkSRS(dir string, checks []check) []string {
	var mu sync.Mutex
	var bad []string
	sem := make(chan struct{}, runtime.NumCPU())
	var wg sync.WaitGroup
	for _, c := range checks {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			kind, _, _ := strings.Cut(c.File, "-") // geosite-ir -> geosite/geosite-ir.srs
			out, _ := exec.Command("sing-box", "rule-set", "match", "-f", "binary", filepath.Join(dir, kind, c.File+".srs"), c.Q).CombinedOutput()
			if strings.Contains(string(out), "match rules") != c.Match {
				mu.Lock()
				bad = append(bad, fmt.Sprintf("sing-box: %s.srs %s %s", c.File, want(c.Match), c.Q))
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	return bad
}
