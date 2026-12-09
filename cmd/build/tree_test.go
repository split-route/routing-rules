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
			"adobe@ads":        {sfx("ads.adobe.example")},
			"ap":               {sfx("ap.example")}, // two letters but not a country: stays bare
			"hm":               {sfx("hm.example")}, // a country code in DB-IP but a brand in v2fly: stays bare
		},
		IPs: map[string][]netip.Prefix{
			"ir":  {netip.MustParsePrefix("2.0.0.0/24")},
			"hm":  {netip.MustParsePrefix("4.0.0.0/24")},
			"cdn": {netip.MustParsePrefix("3.0.0.0/24")},
		},
	}
	cats := []Category{{Name: "ads", Action: "reject", Tag: "category-ads-all"}, {Name: "ir-domains", Action: "direct", Tag: "ir"}}
	tree, src, err := treeFiles(w, cats)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{
		"txt/domain/geosite-ir.txt", "txt/ip/geoip-ir.txt", "txt/ip/cdn.txt", "txt/domain/adobe-ads.txt", "txt/domain/ap.txt", "txt/domain/hm.txt", "txt/ip/geoip-hm.txt", "shadowrocket/ip/cdn.list", "shadowrocket/domain/geosite-ir.list", "shadowrocket/ip/geoip-ir.list",
		"mikrotik/geoip-ir.rsc", "v2ray/geosite.dat", "v2ray/geoip.dat", "adguard/category-ads-all.txt", "adguard/default.txt",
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
	if got, want := string(tree["txt/domain/geosite-ir.txt"]), "a.ir\nb.ir\n"; got != want {
		t.Errorf("txt/domain/geosite-ir.txt = %q, want %q (sorted, bare names, regex skipped)", got, want)
	}
	if !strings.Contains(string(src["domain/only-regex.json"]), "domain_regex") || src["ip/geoip-ir.json"] == nil || src["ip/cdn.json"] == nil {
		t.Errorf("sing-box sources: %v", slices.Collect(func(y func(string) bool) {
			for k := range src {
				if !y(k) {
					return
				}
			}
		}))
	}
}

func TestTreeFilesMergesAttributeAndPlainTag(t *testing.T) {
	w := World{Sites: map[string][]parse.Domain{"a@b": {sfx("x.example")}, "a-b": {sfx("y.example"), sfx("x.example")}}}
	tree, _, err := treeFiles(w, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(tree["txt/domain/a-b.txt"]), "x.example\ny.example\n"; got != want {
		t.Errorf("txt/domain/a-b.txt = %q, want %q (a@b merged into a-b, deduped)", got, want)
	}
}
