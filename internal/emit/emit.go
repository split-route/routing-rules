// Package emit renders Shadowrocket rule lists and the config file.
package emit

import (
	"bufio"
	"bytes"
	_ "embed"
	"fmt"
	"net/netip"
	"slices"
	"strings"
	"text/template"

	"github.com/split-route/routing-rules/internal/parse"
)

var kindPrefix = [...]string{parse.Suffix: "DOMAIN-SUFFIX", parse.Exact: "DOMAIN", parse.Keyword: "DOMAIN-KEYWORD", parse.Regex: "DOMAIN-REGEX"}

// List renders a RULE-SET file. Inputs must already be sorted (merge output),
// so identical inputs give byte-identical output. Shadowrocket has no domain
// regex rule, so regexes are left out.
func List(name string, domains []parse.Domain, cidrs []netip.Prefix) []byte {
	domains = slices.DeleteFunc(slices.Clone(domains), func(d parse.Domain) bool { return d.Kind == parse.Regex })
	var b bytes.Buffer
	fmt.Fprintf(&b, "# NAME: %s\n# TOTAL: %d\n", name, len(domains)+len(cidrs))
	for _, d := range domains {
		fmt.Fprintf(&b, "%s,%s\n", kindPrefix[d.Kind], d.Name)
	}
	for _, p := range cidrs {
		if p.Addr().Is4() {
			fmt.Fprintf(&b, "IP-CIDR,%s,no-resolve\n", p)
		} else {
			fmt.Fprintf(&b, "IP-CIDR6,%s,no-resolve\n", p)
		}
	}
	return b.Bytes()
}

// CountRules counts non-comment, non-empty lines of a rendered list.
func CountRules(b []byte) int {
	n := 0
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		if l := strings.TrimSpace(sc.Text()); l != "" && l[0] != '#' {
			n++
		}
	}
	return n
}

//go:embed templates/shadowrocket.conf.tmpl
var confTmpl string

var tmpl = template.Must(template.New("conf").Parse(confTmpl))

// ConfRule is one RULE-SET line.
type ConfRule struct{ URL, Action string }

// ConfData feeds the config template.
type ConfData struct {
	Repo       string
	BaseURL    string     // where the rule lists are published (comment only)
	ReleaseURL string     // where the config itself is published, for update-url
	Self       string     // this config's own file name, for update-url
	Before     []ConfRule // rule-sets before the .ir TLD rules: early REJECT, private, REJECT, PROXY
	After      []ConfRule // rule-sets after them: DIRECT
}

func Conf(d ConfData) ([]byte, error) {
	var b bytes.Buffer
	err := tmpl.Execute(&b, d)
	return b.Bytes(), err
}
