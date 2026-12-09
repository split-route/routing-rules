package main

import (
	"errors"
	"net/netip"
	"reflect"
	"strings"
	"testing"

	"github.com/split-route/routing-rules/internal/parse"
)

func sfx(n string) parse.Domain { return parse.Domain{Kind: parse.Suffix, Name: n} }
func pfx(s string) netip.Prefix { return netip.MustParsePrefix(s) }

func TestOverlay(t *testing.T) {
	up := World{
		Sites: map[string][]parse.Domain{
			"category-ir":      {sfx("a.ir"), sfx("ads.ir"), sfx("b.ir")},
			"category-ads-ir":  {sfx("ads.ir")},
			"category-ads-all": {sfx("ad.example")},
			"google":           {sfx("google.com")},
		},
		IPs: map[string][]netip.Prefix{"ir": {pfx("2.0.0.0/24")}, "us": {pfx("1.0.0.0/24")}, "au": {pfx("0.0.0.0/4")}},
	}
	cats := []Category{
		{Name: "ir-domains", Tag: "ir", Base: "category-ir", Minus: []string{"category-ads-ir"}},
		{Name: "ir-cidr", Tag: "ir"},
		{Name: "ads", Tag: "category-ads-all"},
		{Name: "off"},
	}
	ours := map[string]catRules{
		"ir-domains": {domains: []parse.Domain{sfx("c.ir")}},
		"ir-cidr":    {cidrs: []netip.Prefix{pfx("2.0.1.0/24")}},
		"ads":        {domains: []parse.Domain{sfx("tracker.example")}},
	} // "off" is disabled: no entry
	w, err := overlay(cats, ours, up)
	if err != nil {
		t.Fatal(err)
	}
	wantSites := map[string][]parse.Domain{
		"ir":               {sfx("a.ir"), sfx("b.ir"), sfx("c.ir")}, // ads.ir taken out of the base
		"category-ads-all": {sfx("ad.example"), sfx("tracker.example")},
	}
	for tag, want := range wantSites {
		if !reflect.DeepEqual(w.Sites[tag], want) {
			t.Errorf("geosite %s = %v, want %v", tag, w.Sites[tag], want)
		}
	}
	if !reflect.DeepEqual(w.Sites["google"], up.Sites["google"]) {
		t.Errorf("an upstream tag nobody names must pass through, got %v", w.Sites["google"])
	}
	if want := []netip.Prefix{pfx("2.0.0.0/23")}; !reflect.DeepEqual(w.IPs["ir"], want) { // joined with DB-IP's ir and aggregated
		t.Errorf("geoip ir = %v, want %v", w.IPs["ir"], want)
	}
	if !reflect.DeepEqual(w.IPs["au"], up.IPs["au"]) {
		t.Errorf("a broad upstream country block must pass through, got %v", w.IPs["au"])
	}
	if len(up.Sites["category-ir"]) != 3 || len(up.IPs["ir"]) != 1 {
		t.Error("overlay must not modify the upstream data it was given")
	}
}

func TestOverlayMissingBase(t *testing.T) {
	cats := []Category{{Name: "x", Base: "nope"}}
	_, err := overlay(cats, map[string]catRules{"x": {}}, World{Sites: map[string][]parse.Domain{}})
	if err == nil || !strings.Contains(err.Error(), "nope") {
		t.Errorf("want an error naming the missing base, got %v", err)
	}
}

func TestUpstreamBlobFallsBack(t *testing.T) {
	dir := t.TempDir()
	ok := func(b []byte) error { return nil }
	b, stale, err := upstreamBlob(dir, "f", func() ([]byte, error) { return []byte("v1"), nil }, ok)
	if err != nil || stale || string(b) != "v1" {
		t.Fatalf("first fetch: %q %v %v", b, stale, err)
	}
	// download fails: the kept copy is used
	b, stale, err = upstreamBlob(dir, "f", func() ([]byte, error) { return nil, errors.New("down") }, ok)
	if err != nil || !stale || string(b) != "v1" {
		t.Fatalf("fallback: %q %v %v", b, stale, err)
	}
	// download succeeds but fails the check: also the kept copy, and it is not overwritten
	reject := func(b []byte) error {
		if string(b) == "bad" {
			return errors.New("too small")
		}
		return nil
	}
	b, stale, err = upstreamBlob(dir, "f", func() ([]byte, error) { return []byte("bad"), nil }, reject)
	if err != nil || !stale || string(b) != "v1" {
		t.Fatalf("rejected download: %q %v %v", b, stale, err)
	}
	// nothing kept: the build must fail
	if _, _, err = upstreamBlob(t.TempDir(), "f", func() ([]byte, error) { return nil, errors.New("down") }, ok); err == nil {
		t.Error("want an error without a kept copy")
	}
}

func TestVerifySum(t *testing.T) {
	data := []byte("abc")
	sum := []byte("ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad  dlc.dat\n")
	if err := verifySum(data, sum); err != nil {
		t.Error(err)
	}
	if err := verifySum([]byte("abd"), sum); err == nil {
		t.Error("want a mismatch")
	}
}
