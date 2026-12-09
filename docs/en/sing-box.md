---
icon: material/cube-outline
---

# sing-box

Rule-sets use format version 1, so they work with sing-box 1.8+ and apps built on older cores (Karing,
Hiddify, NekoBox…). They are named like [SagerNet/sing-geosite](https://github.com/SagerNet/sing-geosite) and
[sing-geoip](https://github.com/SagerNet/sing-geoip): `geosite-<tag>.srs` and `geoip-<tag>.srs`, so a config
that uses those can switch by changing the URL.

## Add rule-sets to your config

```json
{
  "route": {
    "rule_set": [
      {
        "tag": "geosite-category-ads-all",
        "type": "remote",
        "format": "binary",
        "url": "https://raw.githubusercontent.com/split-route/routing-rules/release/sing-box/geosite/geosite-category-ads-all.srs",
        "download_detour": "proxy"
      },
      {
        "tag": "geosite-ir",
        "type": "remote",
        "format": "binary",
        "url": "https://raw.githubusercontent.com/split-route/routing-rules/release/sing-box/geosite/geosite-ir.srs",
        "download_detour": "proxy"
      },
      {
        "tag": "geoip-ir",
        "type": "remote",
        "format": "binary",
        "url": "https://raw.githubusercontent.com/split-route/routing-rules/release/sing-box/geoip/geoip-ir.srs",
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

Every file is `sing-box/geosite/geosite-<tag>.srs` or `sing-box/geoip/geoip-<tag>.srs`:

- **geosite**: every [v2fly domain-list-community](https://github.com/v2fly/domain-list-community) tag
  (`google`, `netflix`, `category-ads-all`…), plus one list per attribute (`geosite-google@cn.srs`).
- **geoip**: every country (`geoip-us`, `geoip-de`…) from [DB-IP](https://db-ip.com), plus `private`.
- **Ours**: `ir` (domains and IP ranges), `category-ads-all`, `malware`, `phishing`, `cryptominers`,
  `sanctioned`, `social`, `nsfw`, `tracking`, `ads-lite`, the CDN lists and more. See
  [File URLs](urls.md#rule-sets) and the [overview](index.md#tags-made-by-this-project).

`geosite-ir` and `geoip-ir` are the v2fly and DB-IP lists with this project's own sources merged in, and
`geosite-category-ads-all` is v2fly's ad list plus ours. `geosite-ir` includes the `.ir` and `.ایران` TLDs.

## Matching Iranian IPs

`geoip-ir` only matches connections that go to an IP address, like `no-resolve` in Shadowrocket. If you
also want domains resolved and matched by IP, add `{ "action": "resolve" }` before the `geoip-ir` rule. That
sends those DNS lookups through your configured DNS server.

All rule-set URLs: [File URLs](urls.md#rule-sets).
