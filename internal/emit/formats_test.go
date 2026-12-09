package emit

import (
	"net/netip"
	"strings"
	"testing"

	"github.com/split-route/routing-rules/internal/parse"
)

var sample = []parse.Domain{{Kind: parse.Suffix, Name: "a.ir"}, {Kind: parse.Exact, Name: "b.com"}, {Kind: parse.Keyword, Name: "ad"}, {Kind: parse.Regex, Name: `^x\.ir$`}}

func TestTextFormats(t *testing.T) {
	cases := map[string]struct{ got, want string }{
		"adguard": {string(AdGuard("x", sample)), "! Title: routing-rules x\n! Homepage: https://github.com/split-route/routing-rules\n||a.ir^\n||b.com^\n"},
		"domains": {string(TextDomains(sample)), "domain:a.ir\nfull:b.com\nkeyword:ad\nregexp:^x\\.ir$\n"},
		"cidrs":   {string(TextCIDRs([]netip.Prefix{netip.MustParsePrefix("2.144.0.0/14"), netip.MustParsePrefix("2a01::/32")})), "2.144.0.0/14\n2a01::/32\n"},
	}
	for name, c := range cases {
		if c.got != c.want {
			t.Errorf("%s:\n got %q\nwant %q", name, c.got, c.want)
		}
	}
	mt := string(MikroTik("IR", []netip.Prefix{netip.MustParsePrefix("2.144.0.0/14"), netip.MustParsePrefix("2a01::/32")}))
	for _, want := range []string{"/ip firewall address-list remove [find list=\"IR\"]\n/ip firewall address-list\nadd list=IR address=2.144.0.0/14\n",
		"/ipv6 firewall address-list remove [find list=\"IR\"]\n/ipv6 firewall address-list\nadd list=IR address=2a01::/32\n"} {
		if !strings.Contains(mt, want) {
			t.Errorf("mikrotik missing %q in\n%s", want, mt)
		}
	}
}
