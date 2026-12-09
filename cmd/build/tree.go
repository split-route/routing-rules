// The publish tree: every tag in every format, one folder per format.

package main

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/split-route/routing-rules/internal/emit"
	"github.com/split-route/routing-rules/internal/merge"
	"github.com/split-route/routing-rules/internal/parse"
)

// treeDirs are the folders of the publish tree that treeFiles fills. sing-box/ is not one of them:
// scripts/compile.sh compiles it from the source rule-sets (srcDirs) with the sing-box CLI.
var (
	treeDirs = []string{"txt", "shadowrocket", "v2ray", "mikrotik", "adguard"}
	srcDirs  = []string{"geosite", "geoip"}
)

// treeFiles renders the publish tree (path -> content) and the sing-box source rule-sets (path -> content,
// not published) that become sing-box/geosite/geosite-<tag>.srs and sing-box/geoip/geoip-<tag>.srs.
//
//	txt/domain/<tag>.txt, txt/ip/<tag>.txt          (country IP files: geoip-<cc>) one name or prefix per line (bare domains; no keyword or regex rules)
//	shadowrocket/domain|ip/<tag>.list               RULE-SET files; regexes are left out, Shadowrocket has none
//	v2ray/geosite.dat, v2ray/geoip.dat              every tag, @attributes restored
//	mikrotik/<tag>.rsc                              address lists, one per geoip tag
//	adguard/<tag>.txt, adguard/default.txt          block lists only: reject categories and the DNS-blocklist extras
func treeFiles(w World, cats []Category) (tree, src map[string][]byte, err error) {
	tree, src = map[string][]byte{}, map[string][]byte{}
	for _, tag := range slices.Sorted(maps.Keys(w.Sites)) {
		d := sortedDomains(w.Sites[tag])
		if len(d) == 0 {
			continue
		}
		b, err := emit.SingBoxDomains(d)
		if err != nil {
			return nil, nil, fmt.Errorf("geosite %s: %w", tag, err)
		}
		src["geosite/"+tag+".json"] = b
		tree["txt/domain/"+tag+".txt"] = emit.TextDomains(d)
		if l := emit.List(tag, d, nil); emit.CountRules(l) > 0 {
			tree["shadowrocket/domain/"+tag+".list"] = l
		}
	}
	var ipTags []emit.Tag
	for _, tag := range slices.Sorted(maps.Keys(w.IPs)) {
		c := w.IPs[tag]
		if len(c) == 0 {
			continue
		}
		b, err := emit.SingBoxCIDRs(c)
		if err != nil {
			return nil, nil, fmt.Errorf("geoip %s: %w", tag, err)
		}
		src["geoip/"+tag+".json"] = b
		name := ipFileName(tag)
		tree["txt/ip/"+name+".txt"] = emit.TextCIDRs(c)
		tree["shadowrocket/ip/"+name+".list"] = emit.List(name, nil, c)
		tree["mikrotik/"+name+".rsc"] = emit.MikroTik(name, c)
		ipTags = append(ipTags, emit.Tag{Name: tag, CIDRs: c})
	}
	tree["v2ray/geosite.dat"] = emit.GeoSiteDat(foldAttrs(w.Sites))
	tree["v2ray/geoip.dat"] = emit.GeoIPDat(ipTags)

	var blocked []parse.Domain
	for _, c := range cats {
		d := w.Sites[c.TagName()]
		if len(d) == 0 || !(c.Action == "reject" || dnsBlocklist[c.Name]) {
			continue
		}
		tree["adguard/"+c.TagName()+".txt"] = emit.AdGuard(c.TagName(), sortedDomains(d))
		if c.Action == "reject" {
			blocked = append(blocked, d...)
		}
	}
	tree["adguard/default.txt"] = emit.AdGuard("default (malware, phishing, cryptominers, ads)", merge.Domains(blocked))
	return tree, src, nil
}

// ipFileName is the file name of an IP tag in the txt, shadowrocket and mikrotik folders. Country codes
// get a "geoip-" prefix there so "us" can't be mistaken for a service; sing-box and v2ray keep bare tags.
// ponytail: a country is any two-letter tag; none of our own tags is one, except ir, which is a country.
func ipFileName(tag string) string {
	if len(tag) == 2 {
		return "geoip-" + tag
	}
	return tag
}

func sortedDomains(in []parse.Domain) []parse.Domain {
	out := slices.Clone(in)
	slices.SortFunc(out, func(a, b parse.Domain) int {
		return cmp.Or(cmp.Compare(a.Kind, b.Kind), cmp.Compare(a.Name, b.Name))
	})
	return out
}

// foldAttrs turns the flat geosite tags back into .dat entries: a "<tag>@<attr>" list is not an entry
// of its own but marks its domains with the attribute in <tag> (geosite:google@cn). A domain that is only
// in the attribute list is added to the tag, so the attribute list is always a subset of it.
func foldAttrs(sites map[string][]parse.Domain) []emit.Tag {
	byName := map[string]*emit.Tag{}
	var order []string
	for _, name := range slices.Sorted(maps.Keys(sites)) {
		tag, _, isAttr := strings.Cut(name, "@")
		t := byName[tag]
		if t == nil {
			t = &emit.Tag{Name: tag, Attrs: map[parse.Domain][]string{}}
			byName[tag] = t
			order = append(order, tag)
		}
		if !isAttr {
			t.Domains = append(t.Domains, sites[name]...)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(sites)) {
		tag, attr, isAttr := strings.Cut(name, "@")
		if !isAttr {
			continue
		}
		t := byName[tag]
		have := map[parse.Domain]bool{}
		for _, d := range t.Domains {
			have[d] = true
		}
		for _, d := range sites[name] {
			if !have[d] {
				have[d] = true
				t.Domains = append(t.Domains, d)
			}
			t.Attrs[d] = append(t.Attrs[d], attr)
		}
	}
	out := make([]emit.Tag, 0, len(order))
	for _, name := range slices.Sorted(slices.Values(order)) {
		t := byName[name]
		t.Domains = sortedDomains(t.Domains)
		for d, a := range t.Attrs {
			slices.Sort(a)
			t.Attrs[d] = slices.Compact(a)
		}
		out = append(out, *t)
	}
	return out
}
