package parse

import (
	"encoding/binary"
	"errors"
	"fmt"
	"net/netip"
	"strings"
)

// v2ray routercommon.Domain.Type values.
const (
	datPlain      = 0 // substring (keyword)
	datRegex      = 1
	datRootDomain = 2 // domain and all subdomains
	datFull       = 3 // exact domain
)

// pbField is one decoded protobuf field: varint fields set num, length-delimited fields set raw.
type pbField struct {
	field int
	wire  int
	num   uint64
	raw   []byte
}

// pbFields splits a message into its fields. Fixed-width fields are skipped:
// the routercommon schema has none, and a reader must ignore what it does not know.
func pbFields(b []byte) ([]pbField, error) {
	var out []pbField
	for len(b) > 0 {
		key, n := binary.Uvarint(b)
		if n <= 0 {
			return nil, errors.New("bad protobuf tag")
		}
		b = b[n:]
		f := pbField{field: int(key >> 3), wire: int(key & 7)}
		switch f.wire {
		case 0:
			v, n := binary.Uvarint(b)
			if n <= 0 {
				return nil, errors.New("bad protobuf varint")
			}
			f.num, b = v, b[n:]
		case 1:
			if len(b) < 8 {
				return nil, errors.New("short protobuf fixed64")
			}
			b = b[8:]
			continue
		case 2:
			l, n := binary.Uvarint(b)
			if n <= 0 || l > uint64(len(b)-n) {
				return nil, errors.New("bad protobuf length")
			}
			f.raw, b = b[n:n+int(l)], b[n+int(l):]
		case 5:
			if len(b) < 4 {
				return nil, errors.New("short protobuf fixed32")
			}
			b = b[4:]
			continue
		default:
			return nil, fmt.Errorf("unsupported protobuf wire type %d", f.wire)
		}
		out = append(out, f)
	}
	return out, nil
}

// GeoSiteDat reads a v2ray/xray GeoSiteList (geosite.dat, dlc.dat) into one
// domain list per lowercase tag. A domain carrying attributes also lands in
// "<tag>@<attr>" lists, the way sing-geosite splits them, so clients that have no
// attribute syntax can use them. Matching types map to Suffix, Exact, Keyword
// and Regex; domains are taken as written, because upstream already normalizes them.
func GeoSiteDat(data []byte) (map[string][]Domain, error) {
	list, err := pbFields(data)
	if err != nil {
		return nil, fmt.Errorf("geosite list: %w", err)
	}
	out := map[string][]Domain{}
	for _, e := range list {
		if e.field != 1 || e.wire != 2 {
			continue
		}
		site, err := pbFields(e.raw)
		if err != nil {
			return nil, fmt.Errorf("geosite entry: %w", err)
		}
		var code string
		for _, f := range site {
			if f.field == 1 && f.wire == 2 {
				code = strings.ToLower(string(f.raw))
			}
		}
		if code == "" {
			return nil, errors.New("geosite entry without a country code")
		}
		for _, f := range site {
			if f.field != 2 || f.wire != 2 {
				continue
			}
			d, attrs, err := datDomain(f.raw)
			if err != nil {
				return nil, fmt.Errorf("geosite %s: %w", code, err)
			}
			out[code] = append(out[code], d)
			for _, a := range attrs {
				out[code+"@"+a] = append(out[code+"@"+a], d)
			}
		}
	}
	return out, nil
}

func datDomain(b []byte) (d Domain, attrs []string, err error) {
	fields, err := pbFields(b)
	if err != nil {
		return d, nil, err
	}
	typ := uint64(datPlain) // proto3 leaves the default value out
	for _, f := range fields {
		switch {
		case f.field == 1 && f.wire == 0:
			typ = f.num
		case f.field == 2 && f.wire == 2:
			d.Name = string(f.raw)
		case f.field == 3 && f.wire == 2:
			a, err := pbFields(f.raw)
			if err != nil {
				return d, nil, err
			}
			for _, af := range a {
				if af.field == 1 && af.wire == 2 {
					attrs = append(attrs, string(af.raw))
				}
			}
		}
	}
	switch typ {
	case datPlain:
		d.Kind = Keyword
	case datRegex:
		d.Kind = Regex
	case datRootDomain:
		d.Kind = Suffix
	case datFull:
		d.Kind = Exact
	default:
		return d, nil, fmt.Errorf("unknown domain type %d", typ)
	}
	if d.Name == "" {
		return d, nil, errors.New("domain without a value")
	}
	return d, attrs, nil
}

// GeoIPDat reads a v2ray/xray GeoIPList (geoip.dat) into one prefix list per
// lowercase tag. Entries marked inverse_match are not a set of ranges and are rejected.
func GeoIPDat(data []byte) (map[string][]netip.Prefix, error) {
	list, err := pbFields(data)
	if err != nil {
		return nil, fmt.Errorf("geoip list: %w", err)
	}
	out := map[string][]netip.Prefix{}
	for _, e := range list {
		if e.field != 1 || e.wire != 2 {
			continue
		}
		geo, err := pbFields(e.raw)
		if err != nil {
			return nil, fmt.Errorf("geoip entry: %w", err)
		}
		var code string
		var cidrs [][]byte
		for _, f := range geo {
			switch {
			case f.field == 1 && f.wire == 2:
				code = strings.ToLower(string(f.raw))
			case f.field == 2 && f.wire == 2:
				cidrs = append(cidrs, f.raw)
			case f.field == 3 && f.wire == 0 && f.num != 0:
				return nil, errors.New("geoip entry with inverse_match")
			}
		}
		if code == "" {
			return nil, errors.New("geoip entry without a country code")
		}
		for _, c := range cidrs {
			p, err := datCIDR(c)
			if err != nil {
				return nil, fmt.Errorf("geoip %s: %w", code, err)
			}
			out[code] = append(out[code], p)
		}
	}
	return out, nil
}

func datCIDR(b []byte) (netip.Prefix, error) {
	fields, err := pbFields(b)
	if err != nil {
		return netip.Prefix{}, err
	}
	var ip []byte
	var bits uint64
	for _, f := range fields {
		switch {
		case f.field == 1 && f.wire == 2:
			ip = f.raw
		case f.field == 2 && f.wire == 0:
			bits = f.num
		}
	}
	addr, ok := netip.AddrFromSlice(ip)
	if !ok || bits > uint64(addr.BitLen()) {
		return netip.Prefix{}, fmt.Errorf("bad CIDR (%d address bytes, %d bits)", len(ip), bits)
	}
	return netip.PrefixFrom(addr, int(bits)), nil
}
