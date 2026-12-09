package parse

import (
	"encoding/hex"
	"net/netip"
	"reflect"
	"strings"
	"testing"
)

func unhex(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(strings.ReplaceAll(s, " ", ""))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// The byte strings are written out by hand from routercommon/common.proto, so
// they check the reader against the schema and not against our own writer.
func TestGeoSiteDat(t *testing.T) {
	tests := []struct {
		name string
		hex  string
		want map[string][]Domain
	}{
		{"root domain", "0a0e 0a0141 1209 0802 1205 612e636f6d", map[string][]Domain{"a": {{Suffix, "a.com"}}}},
		{
			"attribute splits into a tag",
			"0a16 0a0147 1211 0803 1205 622e636f6d 1a06 0a02636e 1001",
			map[string][]Domain{"g": {{Exact, "b.com"}}, "g@cn": {{Exact, "b.com"}}},
		},
		{
			"keyword (type omitted) and regex",
			"0a14 0a0147 1204 1202 6b77 1209 0801 1205 5e782e2a24",
			map[string][]Domain{"g": {{Keyword, "kw"}, {Regex, "^x.*$"}}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := GeoSiteDat(unhex(t, tt.hex))
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGeoIPDat(t *testing.T) {
	got, err := GeoIPDat(unhex(t, "0a0d 0a0141 1208 0a040a000000 1008"))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]netip.Prefix{"a": {netip.MustParsePrefix("10.0.0.0/8")}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestDatErrors(t *testing.T) {
	tests := []struct{ name, hex string }{
		{"truncated length", "0a0e 0a01"},
		{"entry without a code", "0a0b 1209 0802 1205 612e636f6d"},
		{"domain without a value", "0a07 0a0141 1202 0802"},
		{"unknown domain type", "0a0c 0a0141 1207 0809 1203 612e63"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := GeoSiteDat(unhex(t, tt.hex)); err == nil {
				t.Error("want an error")
			}
		})
	}
	if _, err := GeoIPDat(unhex(t, "0a05 0a0141 1801")); err == nil {
		t.Error("inverse_match entry must be rejected")
	}
	if _, err := GeoIPDat(unhex(t, "0a0d 0a0141 1208 0a040a000000 1021")); err == nil {
		t.Error("prefix over 32 bits must be rejected")
	}
}

func TestDBIPCountries(t *testing.T) {
	csv := "1.0.0.0,1.0.0.255,AU\n2.0.0.0,2.0.0.255,IR\n2.0.1.0,2.0.1.255,IR\n::1,::1,ZZ\nbad,row,IR\n"
	got, err := DBIPCountries([]byte(csv))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]netip.Prefix{
		"au": {netip.MustParsePrefix("1.0.0.0/24")},
		"ir": {netip.MustParsePrefix("2.0.0.0/24"), netip.MustParsePrefix("2.0.1.0/24")},
		"zz": {netip.MustParsePrefix("::1/128")},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
