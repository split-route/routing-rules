// Merged rules: config rule order, canaries and v2ray/sing-box geo tags.

package main

import (
	"errors"
	"fmt"
	"log"
	"maps"
	"net/netip"
	"os"
	"slices"
	"strings"

	"github.com/split-route/routing-rules/internal/emit"
	"github.com/split-route/routing-rules/internal/merge"
	"github.com/split-route/routing-rules/internal/parse"
)

// dnsBlocklist marks optional categories that also make sense as DNS blocklists.
var dnsBlocklist = map[string]bool{"ads-lite": true, "tracking": true, "nsfw": true, "social": true}

// ruleOrder lists the merged lists in the default configs' rule order:
// block page, private, REJECT lists, PROXY lists, the .ir TLDs, DIRECT lists.
func ruleOrder(cats []Category, sets map[string]catRules) []merge.Ruleset {
	verdict := map[string]string{"reject": "block", "proxy": "proxy", "direct": "direct"}
	add := func(out []merge.Ruleset, c Category) []merge.Ruleset {
		if r, ok := sets[c.Name]; ok {
			out = append(out, merge.Ruleset{Name: c.Name, Action: verdict[c.Action], Domains: r.domains, CIDRs: r.cidrs})
		}
		return out
	}
	var out []merge.Ruleset
	for _, name := range []string{"ir-injected", "private"} {
		for _, c := range cats {
			if c.Name == name {
				out = add(out, c)
			}
		}
	}
	for _, phase := range []string{"reject", "proxy", "direct"} {
		if phase == "direct" { // DOMAIN-SUFFIX,ir / .ایران come before the DIRECT lists
			out = append(out, merge.Ruleset{Name: "ir TLD", Action: "direct", Domains: []parse.Domain{
				{Kind: parse.Suffix, Name: "ir"}, {Kind: parse.Suffix, Name: "xn--mgba3a4f16a"}}})
		}
		for _, c := range cats {
			if c.Action == phase && c.Name != "ir-injected" && c.Name != "private" {
				out = add(out, c)
			}
		}
	}
	return out
}

// canary is one known answer and the list that decided it ("" for the
// default rule).
type canary struct{ q, want, list string }

// checkCanaries evaluates the known answers in path against the merged lists
// and returns them with one message per mismatch.
func checkCanaries(path string, cats []Category, sets map[string]catRules) (cs []canary, bad []string) {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, []string{err.Error()}
	}
	order := ruleOrder(cats, sets)
	for i, line := range strings.Split(string(b), "\n") {
		line, _, _ = strings.Cut(line, "#")
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		if len(f) != 2 || (f[1] != "block" && f[1] != "direct" && f[1] != "proxy") {
			bad = append(bad, fmt.Sprintf("%s:%d: want \"<domain or IP> <block|direct|proxy>\"", path, i+1))
			continue
		}
		got, list := merge.Verdict(order, f[0])
		cs = append(cs, canary{f[0], f[1], list})
		if got != f[1] {
			if list == "" {
				list = "no list, default rule"
			}
			bad = append(bad, fmt.Sprintf("canary %s: want %s, got %s (%s)", f[0], f[1], got, list))
		}
	}
	log.Printf("canaries: %d checked, %d failed", len(cs), len(bad))
	return cs, bad
}

// toolCheck is one known answer for cmd/verify to test against a compiled
// sing-box rule-set: File is its path below sing-box/ without extension ("domain/geosite-ir"); Match says
// whether it must match Q.
type toolCheck struct {
	File  string `json:"file"`
	Q     string `json:"q"`
	Match bool   `json:"match"`
}

// toolChecks turns the canaries into checks of the compiled rule-sets, so
// data/canaries.txt is the one list of known answers.
func toolChecks(w World, cs []canary, cats []Category, r confRules) []toolCheck {
	tagOf := map[string]string{"ir TLD": "ir"} // canary list name -> published tag
	for _, c := range cats {
		tagOf[c.Name] = c.TagName()
	}
	have := map[string]bool{}
	for _, ref := range slices.Concat(r.Early, r.Private, r.Reject, r.Proxy, r.Direct) {
		if ref.Sites {
			have["domain/"+w.fileName("geosite", ref.Tag)] = true
		}
		if ref.IPs {
			have["ip/"+w.fileName("geoip", ref.Tag)] = true
		}
	}
	var out []toolCheck
	for _, c := range cs {
		kind := "domain/"
		if _, err := netip.ParseAddr(c.q); err == nil {
			kind = "ip/"
		}
		if c.list == "" { // default rule: no rule-set the configs use may match
			for _, f := range slices.Sorted(maps.Keys(have)) {
				if strings.HasPrefix(f, kind) {
					out = append(out, toolCheck{f, c.q, false})
				}
			}
			continue
		}
		if f := kind + w.fileName(map[string]string{"domain/": "geosite", "ip/": "geoip"}[kind], tagOf[c.list]); have[f] {
			out = append(out, toolCheck{f, c.q, true})
		}
	}
	return out
}

type catRules struct {
	cat     Category
	domains []parse.Domain
	cidrs   []netip.Prefix
}

// ruleRef is a published tag a config points at; Sites and IPs say which of its two rule-sets exist.
type ruleRef struct {
	Tag        string
	Sites, IPs bool
}

// confRules are the rule-sets of the kept configs (shadowrocket.conf, karing.json) in rule order:
// Early REJECT, Private DIRECT, REJECT, PROXY, then (after the .ir TLD rules) DIRECT. ruleOrder is the same order for the canaries.
type confRules struct{ Early, Private, Reject, Proxy, Direct []ruleRef }

func buildConfRules(cats []Category, sets map[string]catRules) confRules {
	var r confRules
	add := func(list *[]ruleRef, c Category) {
		s, ok := sets[c.Name]
		if !ok {
			return
		}
		ref := ruleRef{c.TagName(), len(s.domains) > 0, len(s.cidrs) > 0}
		if !ref.Sites && !ref.IPs {
			return
		}
		if i := slices.IndexFunc(*list, func(x ruleRef) bool { return x.Tag == ref.Tag }); i >= 0 { // ir-domains and ir-cidr are one tag
			(*list)[i].Sites, (*list)[i].IPs = (*list)[i].Sites || ref.Sites, (*list)[i].IPs || ref.IPs
			return
		}
		*list = append(*list, ref)
	}
	for _, c := range cats {
		switch {
		case c.Name == "ir-injected": // Iran's block-page range is inside 10.0.0.0/8
			add(&r.Early, c)
		case c.Name == "private":
			add(&r.Private, c)
		case c.Action == "reject":
			add(&r.Reject, c)
		case c.Action == "proxy":
			add(&r.Proxy, c)
		case c.Action == "direct":
			add(&r.Direct, c)
		}
	}
	return r
}

// shadowrocketRules turns refs into RULE-SET lines pointing at the lists on the release branch.
func shadowrocketRules(w World, base, action string, refs []ruleRef) []emit.ConfRule {
	var out []emit.ConfRule
	for _, r := range refs {
		if r.Sites {
			out = append(out, emit.ConfRule{URL: base + "/shadowrocket/domain/" + w.fileName("geosite", r.Tag) + ".list", Action: action})
		}
		if r.IPs {
			out = append(out, emit.ConfRule{URL: base + "/shadowrocket/ip/" + w.fileName("geoip", r.Tag) + ".list", Action: action})
		}
	}
	return out
}

// srsURLs lists the sing-box rule-sets of refs on the release branch.
func srsURLs(w World, base string, refs ...[]ruleRef) []string {
	var out []string
	for _, r := range slices.Concat(refs...) {
		if r.Sites {
			out = append(out, base+"/sing-box/domain/"+w.fileName("geosite", r.Tag)+".srs")
		}
		if r.IPs {
			out = append(out, base+"/sing-box/ip/"+w.fileName("geoip", r.Tag)+".srs")
		}
	}
	return out
}

func ruleString(d parse.Domain) string {
	return [...]string{"DOMAIN-SUFFIX", "DOMAIN", "DOMAIN-KEYWORD", "DOMAIN-REGEX"}[d.Kind] + "," + d.Name
}
