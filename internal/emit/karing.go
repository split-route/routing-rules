package emit

import "encoding/json"

// karingRule is one group in Karing's "diversion rules custom" export format
// (field order matches what Karing writes).
type karingRule struct {
	Outbound string   `json:"outbound"`
	Name     string   `json:"name"`
	Switch   bool     `json:"switch"`
	Or       bool     `json:"or"`
	RuleSet  []string `json:"rule_set"`
}

// Karing renders custom diversion rules that reference sing-box .srs
// rule-sets by URL. Block comes first, then Direct; anything
// unmatched follows Karing's own default (the selected proxy).
func Karing(reject, direct []string) ([]byte, error) {
	doc := struct {
		Rules []karingRule `json:"rules"`
	}{[]karingRule{
		{Outbound: "block", Name: "🚫 Block", Switch: true, Or: true, RuleSet: reject},
		{Outbound: "direct", Name: "✅ Direct", Switch: true, Or: true, RuleSet: direct},
	}}
	b, err := json.MarshalIndent(doc, "", "  ")
	return append(b, '\n'), err
}
