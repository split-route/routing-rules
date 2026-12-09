package emit

import (
	"net/netip"
	"strings"
	"testing"

	"github.com/split-route/routing-rules/internal/parse"
)

func TestList(t *testing.T) {
	got := string(List("x", []parse.Domain{{Kind: parse.Suffix, Name: "a.com"}, {Kind: parse.Exact, Name: "b.com"}, {Kind: parse.Keyword, Name: "ad"}},
		[]netip.Prefix{netip.MustParsePrefix("1.2.3.0/24"), netip.MustParsePrefix("2001:db8::/32")}))
	want := "# NAME: x\n# TOTAL: 5\nDOMAIN-SUFFIX,a.com\nDOMAIN,b.com\nDOMAIN-KEYWORD,ad\nIP-CIDR,1.2.3.0/24,no-resolve\nIP-CIDR6,2001:db8::/32,no-resolve\n"
	if got != want {
		t.Fatalf("got\n%s", got)
	}
	if n := CountRules([]byte(got)); n != 5 {
		t.Fatalf("count %d", n)
	}
}

// Shadowrocket has no domain regex rule: a regex must not reach a .list file or its TOTAL.
func TestListSkipsRegex(t *testing.T) {
	got := string(List("x", []parse.Domain{{Kind: parse.Suffix, Name: "a.com"}, {Kind: parse.Regex, Name: `^ad[0-9]\.b\.com$`}}, nil))
	if want := "# NAME: x\n# TOTAL: 1\nDOMAIN-SUFFIX,a.com\n"; got != want {
		t.Fatalf("got\n%s", got)
	}
}

func TestConfOrder(t *testing.T) {
	b, err := Conf(ConfData{BaseURL: "https://x/release", ReleaseURL: "https://x/dl", Self: "shadowrocket.conf",
		Before: []ConfRule{{"https://x/ir-injected.list", "REJECT"}, {"https://x/private.list", "DIRECT"}, {"https://x/ads.list", "REJECT"}, {"https://x/sanctioned.list", "PROXY"}},
		After:  []ConfRule{{"https://x/ir.list", "DIRECT"}}})
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	order := []string{"update-url = https://x/dl/shadowrocket.conf", "[Rule]", "ir-injected.list,REJECT", "private.list,DIRECT", "ads.list,REJECT", "sanctioned.list,PROXY",
		"DOMAIN-SUFFIX,ir,DIRECT", "ir.list,DIRECT", "GEOIP,IR,DIRECT", "FINAL,PROXY", "[Host]"}
	last := -1
	for _, o := range order {
		i := strings.Index(s, o)
		if i <= last {
			t.Fatalf("%q out of order or missing:\n%s", o, s)
		}
		last = i
	}
}
