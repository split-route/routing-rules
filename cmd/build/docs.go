// Generated docs pages and the domain checker's lists.

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/split-route/routing-rules/internal/emit"
	"github.com/split-route/routing-rules/internal/merge"
	"github.com/split-route/routing-rules/internal/parse"
)

// docLangs are the docs languages with generated pages (docs/<lang>/); each
// non-English one has internal/emit/locales/<lang>.json and Persian templates.
var docLangs = []string{"en", "fa"}

// writeDocs generates the URL and sources pages for every docs language, plus
// the checker's lists (English folder only; other languages load them from there).
func writeDocs(dir string, cfg Config, lists map[string][]byte, health map[string]outcome, sets map[string]catRules) error {
	// Which sources contributed each rule: the checker's .prov files, and
	// each source's rule counts on the sources page.
	prov := map[string][]byte{}
	stats := map[string]srcStat{}
	for _, c := range cfg.Categories {
		if _, ok := lists[c.Name+".list"]; !ok {
			continue
		}
		var srcs []outcome
		for _, s := range cfg.Sources {
			if o := health[s.Name]; s.Category == c.Name && (o.status == "ok" || o.status == "stale") {
				srcs = append(srcs, o)
			}
		}
		prov[c.Name], stats = provenance(srcs, sets[c.Name], stats)
	}
	for _, lang := range docLangs {
		l, err := emit.LoadLocale(lang)
		if err != nil {
			return err
		}
		if err := writeDocPages(filepath.Join(dir, lang), l, cfg, health, stats); err != nil {
			return err
		}
		if m := l.Missing(); len(m) > 0 {
			log.Printf("::warning::docs: %d strings missing from locales/%s.json: %q", len(m), lang, m)
		}
	}
	en := filepath.Join(dir, "en")
	// Download buttons link to release assets (GitHub sends them as attachments),
	// so docs/en/dl only holds the checker's lists; clear any older file copies.
	if err := syncDir(filepath.Join(en, "dl"), nil); err != nil {
		return err
	}
	// Lists the "Check a domain" page loads. Same origin: GitHub's download
	// servers are not known to allow cross-origin fetches.
	checkLists := map[string][]byte{}
	for _, c := range cfg.Categories {
		if b, ok := lists[c.Name+".list"]; ok && c.Name != "ads-lite" {
			checkLists[c.Name+".list"] = b
			checkLists[c.Name+".prov"] = prov[c.Name]
		}
	}
	return syncDir(filepath.Join(en, "dl", "lists"), checkLists)
}

// writeDocPages writes urls.md and sources.md for one language.
func writeDocPages(dir string, l *emit.Locale, cfg Config, health map[string]outcome, stats map[string]srcStat) error {
	st := cfg.Settings
	T := l.T
	base := strings.TrimRight(st.BaseURL, "/")
	// A rule-set file lives on the release branch; a pattern row links to its folder, since there is one file per tag.
	row := func(name, desc string) emit.DocRow {
		return emit.DocRow{Name: name, Desc: desc, URL: base + "/" + name}
	}
	pattern := func(name, desc string) emit.DocRow {
		return emit.DocRow{Name: name, Desc: desc, URL: strings.TrimRight(st.RepoURL, "/") + "/tree/release/" + name[:strings.LastIndexByte(name, '/')]}
	}
	releaseRow := func(name, desc string) emit.DocRow {
		return emit.DocRow{Name: name, Desc: desc, URL: strings.TrimRight(st.ReleaseURL, "/") + "/" + name}
	}
	configs := emit.DocSection{ID: emit.Slug("App configs"), Title: T("App configs"), Note: T("Ready-made configs, published as assets of the latest GitHub release. They point at the rule-sets below.")}
	configs.Rows = append(configs.Rows,
		releaseRow("shadowrocket.conf", T("Shadowrocket config: REJECT, PROXY, DIRECT, GEOIP, FINAL")),
		releaseRow("karing.json", T("Karing custom diversion rules (Block, Direct)")))
	sets := emit.DocSection{ID: emit.Slug("Rule-sets"), Title: T("Rule-sets"), Note: T("One file per tag, on the `release` branch. A tag is a v2fly geosite tag (`google`, `category-ads-all`, `google@cn`), a country code (`ir`, `us`) or one of ours (`cdn`, `private`). `<name>` is the tag (`google@cn` becomes `google-cn`, merged with a tag of that name), with a `geosite-` (domains) or `geoip-` (IP ranges) prefix only for countries: `geoip-us`, `geosite-ir`, but `cdn`. `ir` and `category-ads-all` include this project's own sources.")}
	sets.Rows = append(sets.Rows,
		pattern("sing-box/domain/<name>.srs", T("sing-box rule-set, domains (binary, format version 1)")),
		pattern("sing-box/ip/<name>.srs", T("sing-box rule-set, IP ranges (binary, format version 1)")),
		pattern("shadowrocket/domain/<name>.list", T("Shadowrocket `RULE-SET`, domains")),
		pattern("shadowrocket/ip/<name>.list", T("Shadowrocket `RULE-SET`, IP ranges")),
		pattern("txt/domain/<name>.txt", T("Plain text, one domain per line (no keyword or regex rules)")),
		pattern("txt/ip/<name>.txt", T("Plain text, one IP range per line (IPv4 and IPv6)")),
		pattern("mikrotik/<name>.rsc", T("MikroTik RouterOS script: address list `<tag>`")),
		row("v2ray/geosite.dat", T("v2ray / Xray domain tags, with `@attributes`")),
		row("v2ray/geoip.dat", T("v2ray / Xray IP tags")))
	dnsf := emit.DocSection{ID: emit.Slug("AdGuard Home and Pi-hole"), Title: T("AdGuard Home and Pi-hole"), Note: T("DNS blocklists for AdGuard Home and Pi-hole v6.")}
	dnsf.Rows = append(dnsf.Rows, row("adguard/default.txt", T("Everything the default configs block (malware, phishing, cryptominers, ads)")),
		pattern("adguard/<tag>.txt", T("One blocklist per blocking category")))

	urls, err := emit.URLsPage(l.Lang, emit.URLDocs{RepoURL: st.RepoURL, BaseURL: base, Sections: []emit.DocSection{configs, sets, dnsf}})
	if err != nil {
		return err
	}
	var srcs []emit.DocSource
	for _, s := range cfg.Sources {
		o := health[s.Name]
		day := func(t time.Time) string {
			if t.IsZero() {
				return "—"
			}
			return t.UTC().Format("2006-01-02")
		}
		label := map[string]string{"ok": "✅ " + T("healthy"), "stale": "⚠️ " + T("stale (last good copy)"),
			"FAILED": "❌ " + T("failing"), "disabled": T("disabled"), "skipped": T("disabled")}[o.status]
		srcs = append(srcs, emit.DocSource{Name: s.Name, URL: sourceLink(st.RepoURL, s.URL), Category: s.Category, Format: s.Format, License: s.License,
			Enabled: s.Enabled && catEnabled(cfg, s.Category), Health: label, Fetched: day(o.fetched), Changed: day(o.changed), Rules: "—", Unique: "—"})
		if n, ok := stats[s.Name]; ok {
			srcs[len(srcs)-1].Rules, srcs[len(srcs)-1].Unique = strconv.Itoa(n.rules), strconv.Itoa(n.unique)
		}
	}
	sources, err := emit.SourcesPage(l.Lang, srcs)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := writeIfChanged(filepath.Join(dir, "urls.md"), urls); err != nil {
		return err
	}
	return writeIfChanged(filepath.Join(dir, "sources.md"), sources)
}

// provenance renders which sources contributed each rule of a list, for the
// domain checker: a JSON array of source names, then one hex bitmask per rule
// in the list's order (domains, then IP ranges). A domain rule comes from the
// sources that contained exactly that rule; a merged IP range from every
// source with an overlapping range.
// It also counts, per source, the final rules it contributed to and those no
// other source contributed to (added to stats, keyed by source name); for IP
// ranges, "unique" is the prefixes covering addresses no other source has.
// ponytail: overlap check is O(final × source ranges), fine for a few thousand ranges.
func provenance(srcs []outcome, final catRules, stats map[string]srcStat) ([]byte, map[string]srcStat) {
	if len(srcs) > 64 { // one bit per source in a uint64
		log.Printf("::warning::%s: %d sources; the checker only names the first 64 as a rule's source", final.cat.Name, len(srcs))
		srcs = srcs[:64]
	}
	names := make([]string, len(srcs))
	byRule := map[parse.Domain]uint64{}
	for i, o := range srcs {
		names[i] = o.src.Name
		for _, d := range o.res.Domains {
			byRule[d] |= 1 << i
		}
	}
	var b bytes.Buffer
	nb, _ := json.Marshal(names)
	b.Write(nb)
	b.WriteByte('\n')
	count := func(mask uint64, unique bool) {
		for i := range srcs {
			if mask&(1<<i) == 0 {
				continue
			}
			n := stats[names[i]]
			n.rules++
			if unique && mask&(mask-1) == 0 { // only this source
				n.unique++
			}
			stats[names[i]] = n
		}
	}
	for _, d := range final.domains {
		fmt.Fprintf(&b, "%x\n", byRule[d])
		count(byRule[d], true)
	}
	for _, p := range final.cidrs {
		var mask uint64
		for i, o := range srcs {
			for _, q := range o.res.CIDRs {
				if p.Overlaps(q) {
					mask |= 1 << i
					break
				}
			}
		}
		fmt.Fprintf(&b, "%x\n", mask)
		count(mask, false)
	}
	// A merged range overlaps several sources, so its mask says little about
	// what a source adds. Count instead the prefixes covering the final list's
	// addresses that no other source has: what dropping the source would lose.
	if len(final.cidrs) > 0 {
		outside := merge.Complement(final.cidrs)
		for i, o := range srcs {
			if len(o.res.CIDRs) == 0 {
				continue
			}
			drop := slices.Clone(outside)
			for j, p := range srcs {
				if j != i {
					drop = append(drop, p.res.CIDRs...)
				}
			}
			n := stats[names[i]]
			n.unique += len(merge.Subtract(o.res.CIDRs, drop))
			stats[names[i]] = n
		}
	}
	for _, n := range names { // a source whose rules were all filtered out still gets a row
		stats[n] = stats[n]
	}
	return b.Bytes(), stats
}

// srcStat counts a source's rules in its category's final list.
type srcStat struct{ rules, unique int }

// sourceLink turns a file:/// source (a file in this repo) into a link to it
// on the repo's default branch; other URLs are returned as is.
func sourceLink(repo, u string) string {
	p, ok := strings.CutPrefix(u, "file:///")
	if !ok || repo == "" {
		return u
	}
	return strings.TrimRight(repo, "/") + "/blob/HEAD/" + p
}

func actionDesc(a string) string {
	switch a {
	case "reject":
		return "REJECT"
	case "proxy":
		return "PROXY"
	case "direct":
		return "DIRECT"
	}
	return "optional, not in the config"
}
