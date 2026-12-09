package emit

import (
	"encoding/binary"
	"net/netip"
	"strings"

	"github.com/split-route/routing-rules/internal/parse"
)

// Tag is one geosite/geoip entry (v2ray) or one rule-set (sing-box).
type Tag struct {
	Name    string
	Domains []parse.Domain
	CIDRs   []netip.Prefix
	// Attrs are v2ray @attributes of domains (geosite:google@cn); only the .dat writer uses them.
	Attrs map[parse.Domain][]string
}

// v2ray routercommon.Domain.Type
const (
	v2Plain      = 0 // substring (keyword)
	v2Regex      = 1
	v2RootDomain = 2 // domain and all subdomains
	v2Full       = 3 // exact domain
)

// Protobuf wire helpers (wire type 0 = varint, 2 = length-delimited).
func pbVarint(b []byte, field int, v uint64) []byte {
	b = binary.AppendUvarint(b, uint64(field)<<3)
	return binary.AppendUvarint(b, v)
}

func pbBytes(b []byte, field int, v []byte) []byte {
	b = binary.AppendUvarint(b, uint64(field)<<3|2)
	b = binary.AppendUvarint(b, uint64(len(v)))
	return append(b, v...)
}

// GeoSiteDat encodes a v2ray/xray GeoSiteList:
// GeoSiteList{1: repeated GeoSite{1: country_code, 2: repeated Domain{1: type, 2: value}}}.
// Tags are written in the given order; callers pass them sorted for stable output.
func GeoSiteDat(tags []Tag) []byte {
	var out, site, dom []byte
	for _, t := range tags {
		site = pbBytes(site[:0], 1, []byte(strings.ToUpper(t.Name)))
		for _, d := range t.Domains {
			typ := map[parse.Kind]uint64{parse.Suffix: v2RootDomain, parse.Exact: v2Full, parse.Keyword: v2Plain, parse.Regex: v2Regex}[d.Kind]
			dom = dom[:0]
			if typ != 0 { // proto3 omits default values
				dom = pbVarint(dom, 1, typ)
			}
			dom = pbBytes(dom, 2, []byte(d.Name))
			for _, a := range t.Attrs[d] { // Attribute{1: key, 2: bool_value}
				dom = pbBytes(dom, 3, pbVarint(pbBytes(nil, 1, []byte(a)), 2, 1))
			}
			site = pbBytes(site, 2, dom)
		}
		out = pbBytes(out, 1, site)
	}
	return out
}

// GeoIPDat encodes a v2ray/xray GeoIPList:
// GeoIPList{1: repeated GeoIP{1: country_code, 2: repeated CIDR{1: ip bytes, 2: prefix}}}.
func GeoIPDat(tags []Tag) []byte {
	var out, geo, cidr []byte
	for _, t := range tags {
		geo = pbBytes(geo[:0], 1, []byte(strings.ToUpper(t.Name)))
		for _, p := range t.CIDRs {
			cidr = pbBytes(cidr[:0], 1, p.Addr().AsSlice())
			if p.Bits() != 0 {
				cidr = pbVarint(cidr, 2, uint64(p.Bits()))
			}
			geo = pbBytes(geo, 2, cidr)
		}
		out = pbBytes(out, 1, geo)
	}
	return out
}
