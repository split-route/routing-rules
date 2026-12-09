---
icon: material/cube-outline
---

# sing-box

Rule-sets use format version 1, so they work with sing-box 1.8+ and apps built on older cores (Karing,
Hiddify, NekoBox…). Domain rule-sets are in `sing-box/domain/`, IP rule-sets in `sing-box/ip/`. Files of
countries are named `geosite-<cc>.srs` and `geoip-<cc>.srs` (`geoip-us.srs`); every other list keeps its plain
name (`google.srs`, `cdn.srs`). The names differ from SagerNet's `sing-geosite` and `sing-geoip`, where every file
has the prefix, so a config that uses those needs new URLs.

## Add rule-sets to your config

```json
{
  "route": {
    "rule_set": [
      {
        "tag": "geosite-category-ads-all",
        "type": "remote",
        "format": "binary",
        "url": "https://raw.githubusercontent.com/split-route/routing-rules/release/sing-box/domain/category-ads-all.srs",
        "download_detour": "proxy"
      },
      {
        "tag": "geosite-ir",
        "type": "remote",
        "format": "binary",
        "url": "https://raw.githubusercontent.com/split-route/routing-rules/release/sing-box/domain/geosite-ir.srs",
        "download_detour": "proxy"
      },
      {
        "tag": "geoip-ir",
        "type": "remote",
        "format": "binary",
        "url": "https://raw.githubusercontent.com/split-route/routing-rules/release/sing-box/ip/geoip-ir.srs",
        "download_detour": "proxy"
      }
    ],
    "rules": [
      { "rule_set": "geosite-category-ads-all", "action": "reject" },
      { "rule_set": ["geosite-ir", "geoip-ir"], "outbound": "direct" }
    ],
    "final": "proxy"
  }
}
```

Rule-sets are downloaded through `proxy` (`download_detour`) and refreshed automatically.

## Tags

Every file is `sing-box/domain/<name>.srs` or `sing-box/ip/<name>.srs`. `<name>` is the tag, with a `geosite-` or
`geoip-` prefix only for countries:

- **geosite**: every [v2fly domain-list-community](https://github.com/v2fly/domain-list-community) tag
  (`domain/google.srs`, `domain/category-ads-all.srs`…), plus one list per attribute (`domain/google_cn.srs`).
- **geoip**: every country (`ip/geoip-us.srs`, `ip/geoip-de.srs`…) from [DB-IP](https://db-ip.com), plus `ip/private.srs` and our IP-only lists.
- **Ours**: `ir` (domains and IP ranges), `category-ads-all`, `malware`, `phishing`, `cryptominers`,
  `sanctioned`, `social`, `nsfw`, `tracking`, `ads-lite`, the CDN lists and more. See
  [File URLs](urls.md#rule-sets) and the [overview](index.md#tags-made-by-this-project).

`domain/geosite-ir.srs` and `ip/geoip-ir.srs` are the v2fly and DB-IP lists with this project's own sources merged in, and
`domain/category-ads-all.srs` is v2fly's ad list plus ours. `geosite-ir` includes the `.ir` and `.ایران` TLDs.

## Matching Iranian IPs

`geoip-ir` only matches connections that go to an IP address, like `no-resolve` in Shadowrocket. If you
also want domains resolved and matched by IP, add `{ "action": "resolve" }` before the `geoip-ir` rule. That
sends those DNS lookups through your configured DNS server.

All rule-set URLs: [File URLs](urls.md#rule-sets).
