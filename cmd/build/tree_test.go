package main

import (
	"net/netip"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/split-route/routing-rules/internal/emit"
	"github.com/split-route/routing-rules/internal/parse"
)

func TestFoldAttrsRoundTrip(t *testing.T) {
	// the shape parse.GeoSiteDat returns: attribute lists next to the full tag
	in := map[string][]parse.Domain{
		"google":     {sfx("google.com"), sfx("google.cn"), {Kind: parse.Regex, Name: `^g[0-9]\.com$`}},
		"google@cn":  {sfx("google.cn")},
		"google@ads": {sfx("google.cn"), sfx("ads.google.com")}, // ads.google.com is only listed under the attribute
		"plain":      {sfx("a.com")},
	}
	tags := foldAttrs(in)
	if len(tags) != 2 || tags[0].Name != "google" || tags[1].Name != "plain" {
		t.Fatalf("an attribute list must not be an entry of its own: %+v", tags)
	}
	got, err := parse.GeoSiteDat(emit.GeoSiteDat(tags))
	if err != nil {
		t.Fatal(err)
	}
	for _, tag := range []string{"google@cn", "google@ads", "plain"} {
		if !reflect.DeepEqual(sortedDomains(got[tag]), sortedDomains(in[tag])) { // the .dat is written sorted
			t.Errorf("%s = %v, want %v", tag, got[tag], in[tag])
		}
	}
	if !slices.Contains(got["google"], sfx("ads.google.com")) {
		t.Error("a domain only under an attribute must also be in the tag")
	}
}

func TestTreeFiles(t *testing.T) {
	w := World{
		Sites: map[string][]parse.Domain{
			"ir":               {sfx("b.ir"), sfx("a.ir"), {Kind: parse.Regex, Name: `^x\.ir$`}},
			"category-ads-all": {sfx("ad.example")},
			"only-regex":       {{Kind: parse.Regex, Name: `^x$`}},
		},
		IPs: map[string][]netip.Prefix{"ir": {netip.MustParsePrefix("2.0.0.0/24")}},
	}
	cats := []Category{{Name: "ads", Action: "reject", Tag: "category-ads-all"}, {Name: "ir-domains", Action: "direct", Tag: "ir"}}
	tree, src, err := treeFiles(w, cats)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{
		"txt/domain/ir.txt", "txt/ip/ir.txt", "shadowrocket/domain/ir.list", "shadowrocket/ip/ir.list",
		"mikrotik/ir.rsc", "v2ray/geosite.dat", "v2ray/geoip.dat", "adguard/category-ads-all.txt", "adguard/default.txt",
	} {
		if _, ok := tree[p]; !ok {
			t.Errorf("missing %s", p)
		}
	}
	for _, p := range []string{"adguard/ir.txt", "shadowrocket/domain/only-regex.list"} {
		if _, ok := tree[p]; ok {
			t.Errorf("%s must not exist (direct lists are not block lists; a list of only regexes is empty for Shadowrocket)", p)
		}
	}
	if got, want := string(tree["txt/domain/ir.txt"]), "domain:a.ir\ndomain:b.ir\nregexp:^x\\.ir$\n"; got != want {
		t.Errorf("txt/domain/ir.txt = %q, want %q (sorted, v2fly syntax)", got, want)
	}
	if !strings.Contains(string(src["geosite/only-regex.json"]), "domain_regex") || src["geoip/ir.json"] == nil {
		t.Errorf("sing-box sources: %v", slices.Collect(func(y func(string) bool) {
			for k := range src {
				if !y(k) {
					return
				}
			}
		}))
	}
}
