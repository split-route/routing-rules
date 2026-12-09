// Command build fetches all sources in sources.yaml and writes Shadowrocket
// rule lists, client configs and rule-sets into dist/, binary geo files into
// out/, and the generated docs pages into docs/.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/split-route/routing-rules/internal/emit"
	"github.com/split-route/routing-rules/internal/fetch"
	"github.com/split-route/routing-rules/internal/merge"
	"github.com/split-route/routing-rules/internal/parse"
)

func main() {
	cfgPath := flag.String("config", "sources.yaml", "source registry")
	dist := flag.String("dist", "dist", "output directory")
	cache := flag.String("cache", ".cache", "HTTP + last-known-good cache directory")
	allowPath := flag.String("allowlist", "data/allowlist.txt", "domains never to REJECT")
	canaryPath := flag.String("canaries", "data/canaries.txt", "known answers checked before publishing")
	out := flag.String("out", "out", "directory for binary release assets (geosite.dat, geoip.dat); not committed")
	docs := flag.String("docs", "docs", "docs root (docs/<lang>/) for the generated URL and sources pages and the checker's lists")
	tree := flag.String("tree", "out/tree", "publish tree: txt/, shadowrocket/, v2ray/, mikrotik/, adguard/ (sing-box/ is compiled into it by scripts/compile.sh)")
	src := flag.String("src", "build/src", "sing-box source rule-sets for scripts/compile.sh; not published")
	flag.Parse()
	log.SetFlags(0)
	if err := run(*cfgPath, *dist, *cache, *allowPath, *out, *docs, *canaryPath, *tree, *src); err != nil {
		log.Printf("::error::%v", err)
		os.Exit(1)
	}
}

// run builds every output; nothing is written if a safety check fails.
func run(cfgPath, dist, cacheDir, allowPath, outDir, docsDir, canaryPath, treeDir, srcDir string) error {
	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		return err
	}
	var cfg Config
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(&cfg); err != nil {
		return fmt.Errorf("%s: %w", cfgPath, err)
	}
	cats := map[string]Category{}
	for _, c := range cfg.Categories {
		cats[c.Name] = c
	}
	for _, s := range cfg.Sources {
		if _, ok := cats[s.Category]; !ok {
			return fmt.Errorf("source %s: unknown category %q", s.Name, s.Category)
		}
		if parse.Formats[s.Format] == nil {
			return fmt.Errorf("source %s: unknown format %q", s.Name, s.Format)
		}
	}
	for _, c := range cfg.Categories {
		if len(c.Minus) > 0 && c.Base == "" {
			return fmt.Errorf("category %s: minus needs a base", c.Name)
		}
	}
	allow, err := readAllowlist(allowPath)
	if err != nil {
		return err
	}

	st := cfg.Settings
	f := &fetch.Fetcher{
		Client:   &http.Client{Timeout: st.Timeout, Transport: transport()},
		CacheDir: cacheDir,
		UA:       st.UserAgent,
		MaxBytes: st.MaxBytes,
		Retries:  st.Retries,
		Backoff:  2 * time.Second,
	}
	outcomes := fetchAll(f, cfg, cats, cacheDir)
	up, upStale, err := fetchUpstream(f, cfg, cacheDir)
	if err != nil {
		return fmt.Errorf("build refused, nothing written:\n  %w", err)
	}

	// Per-category merge.
	type built struct {
		cat     Category
		domains []parse.Domain
		cidrs   []netip.Prefix
		body    []byte
	}
	byCat := map[string]*built{}
	for _, c := range cfg.Categories {
		if c.Enabled {
			byCat[c.Name] = &built{cat: c}
		}
	}
	var stale []string
	for _, o := range outcomes {
		b := byCat[o.src.Category]
		if b == nil {
			continue
		}
		b.domains = append(b.domains, o.res.Domains...)
		b.cidrs = append(b.cidrs, o.res.CIDRs...)
		if o.status == "stale" {
			stale = append(stale, o.src.Name)
		}
	}
	for _, b := range byCat {
		b.domains = merge.Domains(b.domains)
		var broad []netip.Prefix
		b.cidrs = slices.DeleteFunc(merge.CIDRs(b.cidrs), func(p netip.Prefix) bool {
			// The private list legitimately holds broad blocks (224.0.0.0/4, fc00::/7).
			if b.cat.Name != "private" && p.Bits() < minBits[p.Addr().Is4()] {
				broad = append(broad, p)
				return true
			}
			return false
		})
		for _, p := range broad {
			log.Printf("::warning::%s: dropped over-broad prefix %s", b.cat.Name, p)
		}
	}

	// A union category is the merge of others, so one file answers "is this address behind any of them".
	for _, c := range cfg.Categories {
		b := byCat[c.Name]
		if b == nil || len(c.Union) == 0 {
			continue
		}
		var all []netip.Prefix
		for _, name := range c.Union {
			if m := byCat[name]; m != nil {
				all = append(all, m.cidrs...)
			}
		}
		b.cidrs = merge.CIDRs(all)
	}

	// Our rules join the upstream tag they are named after; upstream tags nobody names pass through.
	ours := map[string]catRules{}
	for name, b := range byCat {
		ours[name] = catRules{b.cat, b.domains, b.cidrs}
	}
	world, err := overlay(cfg.Categories, ours, up)
	if err != nil {
		return err
	}
	for _, c := range cfg.Categories {
		b := byCat[c.Name]
		if b == nil {
			continue
		}
		if len(ours[c.Name].domains) > 0 || c.Base != "" {
			b.domains = world.Sites[c.TagName()]
		}
		if len(ours[c.Name].cidrs) > 0 {
			b.cidrs = world.IPs[c.TagName()]
		}
	}

	// REJECT lists never block allowlisted domains. Rules that also match
	// ir-domains are kept: the configs check REJECT lists first, so they win.
	var warns []string
	for _, b := range byCat {
		if b.cat.Action != "reject" {
			continue
		}
		var rm []parse.Domain
		b.domains, rm = merge.RemoveAllowed(b.domains, allow)
		for _, d := range rm {
			warns = append(warns, fmt.Sprintf("%s: allowlist blocked %s", b.cat.Name, ruleString(d)))
		}
		if len(b.domains) > 0 {
			world.Sites[b.cat.TagName()] = b.domains
		}
	}
	slices.Sort(warns)
	for _, w := range warns {
		log.Printf("::warning::ALLOWLIST HIT — %s (removed from REJECT list)", w)
	}

	// Render. An enabled list with no rules means every source failed or a
	// parser broke; refuse to publish it. Big swings are allowed.
	var fatal []string
	for _, c := range cfg.Categories {
		b := byCat[c.Name]
		if b == nil {
			continue
		}
		b.body = emit.List(c.Name, b.domains, b.cidrs)
		n := len(b.domains) + len(b.cidrs)
		if n == 0 {
			fatal = append(fatal, c.Name+": list is empty")
		}
		if st.ListCapWarn > 0 && n > st.ListCapWarn {
			log.Printf("::warning::%s: %d rules exceeds list_cap_warn %d (iOS network extension memory)", c.Name, n, st.ListCapWarn)
		}
	}

	printSummary(outcomes, cfg.Categories, func(name string) (int, int) {
		b := byCat[name]
		if b == nil {
			return 0, 0
		}
		return len(b.domains) + len(b.cidrs), len(b.body)
	})
	log.Printf("upstream: %d geosite tags, %d geoip tags", len(world.Sites), len(world.IPs))
	if len(upStale) > 0 {
		log.Printf("::warning::using last-known-good upstream files: %s", strings.Join(upStale, ", "))
	}
	if len(stale) > 0 {
		log.Printf("::warning::using last-known-good data for: %s", strings.Join(stale, ", "))
	}
	sets := map[string]catRules{}
	for name, b := range byCat {
		sets[name] = catRules{b.cat, b.domains, b.cidrs}
	}
	canaries, bad := checkCanaries(canaryPath, cfg.Categories, sets)
	fatal = append(fatal, bad...)
	if len(fatal) > 0 {
		return fmt.Errorf("build refused, nothing written:\n  %s", strings.Join(fatal, "\n  "))
	}

	// The kept configs (Shadowrocket, Karing) point at the rule-sets on the release branch;
	// the configs themselves are release assets.
	if st.BaseURL == "" || st.ReleaseURL == "" {
		return errors.New("settings.base_url and settings.release_url must be set")
	}
	base, releaseURL := strings.TrimRight(st.BaseURL, "/"), strings.TrimRight(st.ReleaseURL, "/")
	rules := buildConfRules(cfg.Categories, sets)
	conf, err := emit.Conf(emit.ConfData{Repo: st.RepoURL, BaseURL: base, ReleaseURL: releaseURL, Self: "shadowrocket.conf",
		Before: slices.Concat(shadowrocketRules(world, base, "REJECT", rules.Early), shadowrocketRules(world, base, "DIRECT", rules.Private),
			shadowrocketRules(world, base, "REJECT", rules.Reject), shadowrocketRules(world, base, "PROXY", rules.Proxy)),
		After: shadowrocketRules(world, base, "DIRECT", rules.Direct)})
	if err != nil {
		return err
	}
	// Karing has no PROXY group here: unmatched traffic already uses the selected proxy.
	karing, err := emit.Karing(srsURLs(world, base, rules.Early, rules.Reject), srsURLs(world, base, rules.Private, rules.Direct))
	if err != nil {
		return err
	}
	if err := syncDir(dist, map[string][]byte{"shadowrocket.conf": conf, "karing.json": karing}); err != nil {
		return err
	}

	// The publish tree: every tag in every format.
	tree, src, err := treeFiles(world, cfg.Categories)
	if err != nil {
		return err
	}
	if err := syncTree(treeDir, treeDirs, tree); err != nil {
		return err
	}
	if err := syncTree(srcDir, srcDirs, src); err != nil {
		return err
	}
	log.Printf("tree: %d files in %s, %d sing-box sources in %s", len(tree), treeDir, len(src), srcDir)

	// Known answers for cmd/verify, which tests the compiled rule-sets with sing-box.
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	checks, err := json.MarshalIndent(toolChecks(world, canaries, cfg.Categories, rules), "", "  ")
	if err != nil {
		return err
	}
	if err := writeIfChanged(filepath.Join(outDir, "checks.json"), checks); err != nil {
		return err
	}

	lists := map[string][]byte{} // per category, for the domain checker
	for _, c := range cfg.Categories {
		if b := byCat[c.Name]; b != nil {
			lists[c.Name+".list"] = b.body
		}
	}
	health := map[string]outcome{}
	for _, o := range outcomes {
		health[o.src.Name] = o
	}
	return writeDocs(docsDir, cfg, lists, health, sets)
}
