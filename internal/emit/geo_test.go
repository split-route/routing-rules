package emit

import (
	"bytes"
	"encoding/json"
	"net/netip"
	"reflect"
	"strings"
	"testing"

	"github.com/split-route/routing-rules/internal/parse"
)

func TestGeoSiteDat(t *testing.T) {
	got := GeoSiteDat([]Tag{{Name: "ads", Domains: []parse.Domain{
		{Kind: parse.Suffix, Name: "a.io"}, {Kind: parse.Exact, Name: "b.io"}, {Kind: parse.Keyword, Name: "ad"},
	}}})
	want := []byte{
		0x0a, 0x1f, // GeoSiteList.entry, len 31
		0x0a, 0x03, 'A', 'D', 'S', // country_code
		0x12, 0x08, 0x08, 0x02, 0x12, 0x04, 'a', '.', 'i', 'o', // RootDomain a.io
		0x12, 0x08, 0x08, 0x03, 0x12, 0x04, 'b', '.', 'i', 'o', // Full b.io
		0x12, 0x04, 0x12, 0x02, 'a', 'd', // Plain (type omitted) ad
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("got  % x\nwant % x", got, want)
	}
}

func TestGeoIPDat(t *testing.T) {
	got := GeoIPDat([]Tag{{Name: "ir", CIDRs: []netip.Prefix{netip.MustParsePrefix("2.144.0.0/14"), netip.MustParsePrefix("::/0")}}})
	want := []byte{
		0x0a, 0x22, // GeoIPList.entry, len 34
		0x0a, 0x02, 'I', 'R',
		0x12, 0x08, 0x0a, 0x04, 2, 144, 0, 0, 0x10, 14, // v4, prefix 14
		0x12, 0x12, 0x0a, 0x10, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, // ::/0, prefix omitted
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("got  % x\nwant % x", got, want)
	}
}

func TestSingBox(t *testing.T) {
	b, err := SingBoxDomains([]parse.Domain{{Kind: parse.Suffix, Name: "z.io"}, {Kind: parse.Exact, Name: "a.io"}, {Kind: parse.Keyword, Name: "ad"}})
	if err != nil {
		t.Fatal(err)
	}
	var rs struct {
		Version int `json:"version"`
		Rules   []map[string][]string
	}
	if err := json.Unmarshal(b, &rs); err != nil {
		t.Fatal(err)
	}
	r := rs.Rules[0]
	if rs.Version != SingBoxVersion || strings.Join(r["domain"], ",") != "a.io" || strings.Join(r["domain_suffix"], ",") != "z.io" || strings.Join(r["domain_keyword"], ",") != "ad" {
		t.Fatalf("unexpected rule-set: %s", b)
	}
}

func TestKaring(t *testing.T) {
	b, err := Karing([]string{"https://x/geosite-ads.srs", "https://x/geoip-malware.srs"}, []string{"https://x/geosite-ir.srs", "https://x/geoip-ir.srs", "https://x/geoip-private.srs"})
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Rules []struct {
			Outbound string   `json:"outbound"`
			Switch   bool     `json:"switch"`
			Or       bool     `json:"or"`
			RuleSet  []string `json:"rule_set"`
		} `json:"rules"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	r := doc.Rules
	if len(r) != 2 || r[0].Outbound != "block" || r[1].Outbound != "direct" || !r[0].Switch || !r[0].Or ||
		r[0].RuleSet[0] != "https://x/geosite-ads.srs" || r[1].RuleSet[2] != "https://x/geoip-private.srs" {
		t.Fatalf("unexpected karing rules:\n%s", b)
	}
}

// A regex must survive the writers: the .dat encoder once mapped every unknown
// kind to type 0 and turned regexes into keywords.
func TestRegexKind(t *testing.T) {
	in := []parse.Domain{{Kind: parse.Suffix, Name: "a.com"}, {Kind: parse.Keyword, Name: "kw"}, {Kind: parse.Regex, Name: `^ads[0-9]+\.example\.com$`}}
	got, err := parse.GeoSiteDat(GeoSiteDat([]Tag{{Name: "x", Domains: in}}))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got["x"], in) {
		t.Errorf("dat round trip: got %v, want %v", got["x"], in)
	}
	sb, err := SingBoxDomains(in)
	if err != nil {
		t.Fatal(err)
	}
	if want := `"domain_regex":["^ads[0-9]+\\.example\\.com$"]`; !strings.Contains(string(sb), want) {
		t.Errorf("sing-box output lacks %s: %s", want, sb)
	}
}
