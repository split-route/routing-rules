// Upstream base data (v2fly geosite, DB-IP geoip) and the merge of our sources into it.

package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"maps"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/split-route/routing-rules/internal/fetch"
	"github.com/split-route/routing-rules/internal/merge"
	"github.com/split-route/routing-rules/internal/parse"
)

// World is every published tag: geosite tags hold domains, geoip tags hold address ranges.
// The two namespaces are separate (ir has both).
type World struct {
	Sites map[string][]parse.Domain
	IPs   map[string][]netip.Prefix
}

// Floors for upstream data. A truncated or wrong file parses fine and would publish near-empty
// rule-sets for hundreds of tags, so a result below these counts is refused like a failed fetch.
const (
	minSiteTags = 1000    // dlc.dat has ~1500 tags
	minIPTags   = 200     // DB-IP Lite has ~250 countries
	minIPRanges = 500_000 // ~1.4M ranges in DB-IP Lite
)

// fetchUpstream downloads the base data and returns it with the names of the files that fell back to
// their last-known-good copy. A file that can be neither fetched nor restored fails the build.
func fetchUpstream(f *fetch.Fetcher, cfg Config, cacheDir string) (w World, stale []string, err error) {
	u := cfg.Upstream
	if u.GeositeURL == "" || u.GeositeSumURL == "" || u.GeoipURL == "" {
		return w, nil, fmt.Errorf("upstream: geosite_url, geosite_sum_url and geoip_url must be set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	limit := cfg.Settings.MaxBytes

	_, st, err := upstreamBlob(cacheDir, "dlc.dat", func() ([]byte, error) {
		b, err := f.Get(ctx, u.GeositeURL, limit)
		if err != nil {
			return nil, err
		}
		sum, err := f.Get(ctx, u.GeositeSumURL, 4096)
		if err != nil {
			return nil, err
		}
		return b, verifySum(b, sum)
	}, func(b []byte) (err error) {
		w.Sites, err = parse.GeoSiteDat(b)
		if err == nil && len(w.Sites) < minSiteTags {
			err = fmt.Errorf("only %d geosite tags (want %d+)", len(w.Sites), minSiteTags)
		}
		return err
	})
	if err != nil {
		return w, nil, err
	}
	if st {
		stale = append(stale, "dlc.dat")
	}

	_, st, err = upstreamBlob(cacheDir, "dbip-country.csv.gz", func() ([]byte, error) {
		return getMonthly(ctx, f, u.GeoipURL, limit)
	}, func(b []byte) (err error) {
		w.IPs, err = parse.DBIPCountries(b)
		if err != nil {
			return err
		}
		delete(w.IPs, "zz") // DB-IP's "unknown": not a country
		n := 0
		for cc, ps := range w.IPs {
			n += len(ps)
			// Country data legitimately holds broad blocks (2004::/14), so only a default route is refused.
			w.IPs[cc] = merge.CIDRs(slices.DeleteFunc(ps, func(p netip.Prefix) bool { return p.Bits() == 0 }))
		}
		if len(w.IPs) < minIPTags || n < minIPRanges {
			err = fmt.Errorf("only %d countries and %d ranges (want %d+ and %d+)", len(w.IPs), n, minIPTags, minIPRanges)
		}
		return err
	})
	if err != nil {
		return w, nil, err
	}
	if st {
		stale = append(stale, "dbip-country.csv.gz")
	}
	return w, stale, nil
}

// verifySum checks data against a "<sha256>  <name>" line.
func verifySum(data, sum []byte) error {
	want, _, _ := strings.Cut(strings.TrimSpace(string(sum)), " ")
	got := sha256.Sum256(data)
	if !strings.EqualFold(hex.EncodeToString(got[:]), want) {
		return fmt.Errorf("sha256 mismatch (want %.12s…)", want)
	}
	return nil
}

// upstreamBlob returns the file get downloads once check accepts it, and keeps it as the last-known-good
// copy. If the download or the check fails, the kept copy is checked and used instead (stale is true).
func upstreamBlob(cacheDir, name string, get func() ([]byte, error), check func([]byte) error) (b []byte, stale bool, err error) {
	path := filepath.Join(cacheDir, "upstream", name)
	b, err = get()
	if err == nil {
		if err = check(b); err == nil {
			if werr := os.MkdirAll(filepath.Dir(path), 0o755); werr == nil {
				werr = os.WriteFile(path+".tmp", b, 0o644)
				if werr == nil {
					werr = os.Rename(path+".tmp", path)
				}
				if werr != nil {
					log.Printf("::warning::upstream %s: saving last-known-good: %v", name, werr)
				}
			}
			return b, false, nil
		}
	}
	old, rerr := os.ReadFile(path)
	if rerr != nil {
		return nil, false, fmt.Errorf("upstream %s: %w, and no last-known-good copy", name, err)
	}
	if cerr := check(old); cerr != nil {
		return nil, false, fmt.Errorf("upstream %s: %v, and the last-known-good copy is bad too: %w", name, err, cerr)
	}
	log.Printf("::warning::upstream %s: %v; using last-known-good", name, err)
	return old, true, nil
}

// overlay merges our categories into the upstream tags: a category's rules are unioned with the upstream
// tag of its TagName (or with its Base, minus the Minus tags). Upstream tags no category names pass
// through untouched, so the published tags stay what upstream defines. Our own prefixes were
// already checked for over-broad blocks per category; upstream's are taken as they are.
func overlay(cats []Category, ours map[string]catRules, up World) (World, error) {
	w := World{Sites: maps.Clone(up.Sites), IPs: maps.Clone(up.IPs)}
	for _, c := range cats {
		r, ok := ours[c.Name]
		if !ok {
			continue
		}
		tag := c.TagName()
		if c.Base != "" {
			base, ok := up.Sites[c.Base]
			if !ok {
				return w, fmt.Errorf("category %s: base %q is not an upstream geosite tag", c.Name, c.Base)
			}
			drop := map[parse.Domain]bool{}
			for _, m := range c.Minus {
				ms, ok := up.Sites[m]
				if !ok {
					return w, fmt.Errorf("category %s: minus %q is not an upstream geosite tag", c.Name, m)
				}
				for _, d := range ms {
					drop[d] = true
				}
			}
			w.Sites[tag] = slices.DeleteFunc(slices.Clone(base), func(d parse.Domain) bool { return drop[d] })
		}
		if len(r.domains) > 0 || c.Base != "" {
			w.Sites[tag] = merge.Domains(slices.Concat(w.Sites[tag], r.domains))
		}
		if len(r.cidrs) > 0 {
			w.IPs[tag] = merge.CIDRs(slices.Concat(w.IPs[tag], r.cidrs))
		}
	}
	return w, nil
}
