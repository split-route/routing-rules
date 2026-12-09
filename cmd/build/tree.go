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
	srcDirs  = []string{"domain", "ip"}
)

// treeFiles renders the publish tree (path -> content) and the sing-box source rule-sets (path -> content,
// not published) that become sing-box/domain/<name>.srs and sing-box/ip/<name>.srs (<name> from World.fileName).
//
//	txt/domain/<tag>.txt, txt/ip/<tag>.txt          (<name>: see World.fileName) one name or prefix per line (bare domains; no keyword or regex rules)
//	shadowrocket/domain|ip/<tag>.list               RULE-SET files; regexes are left out, Shadowrocket has none
//	v2ray/geosite.dat, v2ray/geoip.dat              every tag, @attributes restored
//	mikrotik/<tag>.rsc                              address lists, one per geoip tag
//	adguard/<tag>.txt, adguard/default.txt          block lists only: reject categories and the DNS-blocklist extras
func treeFiles(w World, cats []Category) (tree, src map[string][]byte, err error) {
	tree, src = map[string][]byte{}, map[string][]byte{}
	taken := map[string]string{} // file name -> tag, to catch "a@b" colliding with a tag named "a_b"
	claim := func(kind, tag string) (string, error) {
		name := w.fileName(kind, tag)
		if other, ok := taken[kind+"/"+name]; ok {
			return "", fmt.Errorf("%s tags %q and %q both map to file name %q", kind, other, tag, name)
		}
		taken[kind+"/"+name] = tag
		return name, nil
	}
	for _, tag := range slices.Sorted(maps.Keys(w.Sites)) {
		d := sortedDomains(w.Sites[tag])
		if len(d) == 0 {
			continue
		}
		b, err := emit.SingBoxDomains(d)
		if err != nil {
			return nil, nil, fmt.Errorf("geosite %s: %w", tag, err)
		}
		name, err := claim("geosite", tag)
		if err != nil {
			return nil, nil, err
		}
		src["domain/"+name+".json"] = b
		tree["txt/domain/"+name+".txt"] = emit.TextDomains(d)
		if l := emit.List(name, d, nil); emit.CountRules(l) > 0 {
			tree["shadowrocket/domain/"+name+".list"] = l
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
		name, err := claim("geoip", tag)
		if err != nil {
			return nil, nil, err
		}
		src["ip/"+name+".json"] = b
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

// siteCountries are the two-letter domain tags that are countries. Most two-letter v2fly tags are brands that
// collide with a country code (hm = H&M, not Heard Island; sb, st), so a domain tag is not a country just because
// DB-IP has the code. Add a country here when one of our categories merges into a new two-letter domain tag.
var siteCountries = map[string]bool{"cn": true, "ir": true}

// fileName is the file name of a tag in the per-tag formats (sing-box, shadowrocket, txt, mikrotik).
// Only country tags carry the geosite-/geoip- prefix ("geoip-us"); kind is "geosite" or "geoip".
// Every other tag keeps its bare name ("cdn", "google"), so no prefix suggests a geography it doesn't have.
// An "@attribute" tag becomes "_attribute". An IP tag is a country when it is a two-letter DB-IP code; the .dat files keep bare tags.
func (w World) fileName(kind, tag string) string {
	// "-" would collide: v2fly has both aws-cn and aws@cn (and 7 more such pairs)
	tag = strings.ReplaceAll(tag, "@", "_") // adobe@ads -> adobe_ads: no "@" in URLs
	if len(tag) == 2 && w.IPs[tag] != nil && (kind == "geoip" || siteCountries[tag]) {
		return kind + "-" + tag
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
