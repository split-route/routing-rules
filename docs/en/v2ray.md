---
icon: material/alpha-x-circle-outline
---

# v2ray / Xray

`geosite.dat` and `geoip.dat` use the standard v2ray format, so they work in Xray, v2ray, v2rayN, v2rayNG
and other Xray-based apps.

Set these as the custom geo file URLs in your app:

`geosite.dat`

```
https://raw.githubusercontent.com/split-route/routing-rules/release/v2ray/geosite.dat
```

`geoip.dat`

```
https://raw.githubusercontent.com/split-route/routing-rules/release/v2ray/geoip.dat
```

Opening these URLs in a browser downloads the files.

## Tags

| File | Tags |
|------|------|
| `geosite.dat` | every [v2fly domain-list-community](https://github.com/v2fly/domain-list-community) tag with its `@attributes` (`geosite:google@cn`), plus ours |
| `geoip.dat` | every country from [DB-IP](https://db-ip.com) (`geoip:ir`, `geoip:us`…), plus `private` and ours |

`geosite:ir` and `geoip:ir` are the v2fly and DB-IP lists with this project's own sources merged in, and
`geosite:category-ads-all` is v2fly's ad list plus ours. Ours also includes `malware`, `phishing`,
`cryptominers`, `sanctioned`, `social`, `nsfw`, `tracking`, `ads-lite`, `cdn`, `cloudflare`, `telegram`, `tor`
and more: see the [overview](index.md#tags-made-by-this-project).

!!! warning "Check before replacing your stock geo files"
    `geosite.dat` is a full copy of v2fly's, so stock rules keep working. `geoip.dat` has countries and
    network lists, but not every tag of the stock file (for example service tags such as `geoip:google` may
    be missing). To keep the stock files and load these under another name (Xray only):

    ```
    ext:iran-geosite.dat:ir
    ext:iran-geoip.dat:ir
    ```

## Example routing

```json
{
  "routing": {
    "domainStrategy": "IPIfNonMatch",
    "rules": [
      { "type": "field", "domain": ["geosite:private"], "outboundTag": "direct" },
      { "type": "field", "ip": ["geoip:private"], "outboundTag": "direct" },
      { "type": "field", "domain": ["geosite:malware", "geosite:phishing", "geosite:category-ads-all"], "outboundTag": "block" },
      { "type": "field", "domain": ["geosite:ir"], "outboundTag": "direct" },
      { "type": "field", "ip": ["geoip:ir"], "outboundTag": "direct" },
      { "type": "field", "network": "tcp,udp", "outboundTag": "proxy" }
    ]
  }
}
```

It expects outbounds tagged `proxy`, `direct` and `block` (blackhole). `IPIfNonMatch` resolves domains that
no domain rule matched, so `geoip:ir` also catches Iranian sites missing from `geosite:ir`.

## v2rayN / v2rayNG

Set the two URLs above as the custom geo files in the app's settings, then add routing rules that use the
tags, such as the example above.
