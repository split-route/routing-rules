package emit

import (
	"bytes"
	"fmt"
	"net/netip"

	"github.com/split-route/routing-rules/internal/parse"
)

// MikroTik renders a RouterOS script that replaces the address list `list`
// (IPv4 and IPv6) with the given prefixes.
func MikroTik(list string, cidrs []netip.Prefix) []byte {
	var b bytes.Buffer
	fmt.Fprintf(&b, "# routing-rules: IP ranges as the RouterOS address list %q.\n# Re-running replaces the list.\n", list)
	for _, v4 := range []bool{true, false} {
		menu := "/ipv6 firewall address-list"
		if v4 {
			menu = "/ip firewall address-list"
		}
		fmt.Fprintf(&b, "%s remove [find list=%q]\n%s\n", menu, list, menu)
		for _, p := range cidrs {
			if p.Addr().Is4() == v4 {
				fmt.Fprintf(&b, "add list=%s address=%s\n", list, p)
			}
		}
	}
	return b.Bytes()
}

// AdGuard renders an AdGuard Home / Pi-hole v6 blocklist. Every entry uses
// "||x^" (x and its subdomains), the form both understand; exact entries are
// widened to their subdomains, as DNS blocklists usually are.
func AdGuard(title string, domains []parse.Domain) []byte {
	var b bytes.Buffer
	fmt.Fprintf(&b, "! Title: routing-rules %s\n! Homepage: https://github.com/split-route/routing-rules\n", title)
	for _, d := range domains {
		if d.Kind.Literal() {
			b.WriteString("||" + d.Name + "^\n")
		}
	}
	return b.Bytes()
}

// TextDomains renders a bare domain list, one name per line. Suffix and exact
// rules both become the plain name (consumers treat it as a suffix); keyword and
// regex rules have no plain form and are left out.
func TextDomains(domains []parse.Domain) []byte {
	var b bytes.Buffer
	seen := make(map[string]bool, len(domains))
	for _, d := range domains {
		if !d.Kind.Literal() || seen[d.Name] {
			continue
		}
		seen[d.Name] = true
		b.WriteString(d.Name + "\n")
	}
	return b.Bytes()
}

// TextCIDRs renders an address list, one prefix per line, both families.
func TextCIDRs(cidrs []netip.Prefix) []byte {
	var b bytes.Buffer
	for _, p := range cidrs {
		b.WriteString(p.String() + "\n")
	}
	return b.Bytes()
}
