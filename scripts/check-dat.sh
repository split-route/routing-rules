#!/usr/bin/env bash
# Loads the generated v2ray/geosite.dat and geoip.dat into Xray with a routing config that names tags
# the project depends on (ir and its attribute-less lists, our merged ads list, an @attribute, a country,
# cdn, private). Xray refuses the config if a tag is missing or the file is malformed.
# Usage: check-dat.sh <tree dir>. Needs xray.
set -euo pipefail
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cat > "$tmp/xray.json" <<'JSON'
{ "routing": { "rules": [
    { "type": "field", "outboundTag": "direct", "domain": [
        "geosite:ir", "geosite:category-ads-all", "geosite:private", "geosite:google@cn", "geosite:malware", "geosite:phishing" ] },
    { "type": "field", "outboundTag": "direct", "ip": [
        "geoip:ir", "geoip:us", "geoip:cdn", "geoip:private", "geoip:tor" ] } ] },
  "outbounds": [ { "tag": "direct", "protocol": "freedom" } ] }
JSON
XRAY_LOCATION_ASSET="$1/v2ray" xray run -test -c "$tmp/xray.json"
