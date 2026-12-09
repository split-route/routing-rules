---
hide:
  - navigation
  - toc
---

<div class="vr-hero" markdown>

# Routing Rules

Routing rules and ready-made configs for proxy and VPN clients, rebuilt daily from public lists. Domestic
sites and IP ranges go direct (currently for **Iran**), sites that block domestic IPs go through the proxy,
and ads, trackers, malware, phishing and cryptominers are blocked. Rule-sets for every
[v2fly](https://github.com/v2fly/domain-list-community) domain tag and every country, in sing-box, v2ray/Xray,
Shadowrocket, text and MikroTik formats, with ready-made configs for Shadowrocket and Karing.

[:material-rocket-launch-outline: Get started](#pick-your-client){ .md-button .md-button--primary }
[:material-magnify: Check a domain](check.md){ .md-button }
[:material-download: Latest release](https://github.com/split-route/routing-rules/releases/latest){ .md-button }

</div>

## What the rules do

```mermaid
flowchart LR
    A([Connection]) --> B{DNS block page, malware,<br/>phishing, cryptominer, ad<br/>or tracker?}
    B -- yes --> R[Block]
    B -- no --> C{Site that blocks<br/>Iranian IPs?}
    C -- yes --> P[Proxy]
    C -- no --> D{Iranian domain<br/>or IP range?}
    D -- yes --> X[Direct]
    D -- no --> P
```

<div class="grid cards" markdown>

-   :material-shield-check-outline:{ .lg .middle } **Block**

    ---

    Ads and trackers (including Iranian ad networks), malware, phishing and cryptominers.

-   :material-earth:{ .lg .middle } **Proxy**

    ---

    Sites that refuse Iranian IPs, and everything not listed as Iranian.

-   :material-home-outline:{ .lg .middle } **Direct**

    ---

    Iranian sites and IP ranges, so domestic services stay fast and don't see a foreign IP.

-   :material-update:{ .lg .middle } **Updated daily**

    ---

    Rebuilt from v2fly, DB-IP and this project's own sources, and validated with sing-box and Xray.

</div>

## Pick your client

### Apps

Ready-made configs in the app's own format.

<div class="grid cards" markdown>

-   :material-rocket-launch-outline:{ .lg .middle } **Shadowrocket**

    ---

    :material-apple: iOS. Import one URL.

    [:octicons-arrow-right-24: Guide](shadowrocket.md)

-   :material-vector-polyline:{ .lg .middle } **Karing**

    ---

    :material-apple: :material-android: :material-microsoft-windows: :material-linux: Import a rules file.

    [:octicons-arrow-right-24: Guide](karing.md)

</div>

### Cores

For your own config, or apps that load rule-sets or geo files (also v2rayN, v2rayNG, Hiddify, NekoBox and
other apps built on them).

<div class="grid cards" markdown>

-   :material-cube-outline:{ .lg .middle } **sing-box**

    ---

    `.srs` rule-sets for every tag, in `domain/` and `ip/` folders.

    [:octicons-arrow-right-24: Guide](sing-box.md)

-   :material-alpha-x-circle-outline:{ .lg .middle } **v2ray / Xray**

    ---

    `geosite.dat` and `geoip.dat` for Xray-based clients.

    [:octicons-arrow-right-24: Guide](v2ray.md)

</div>

### More

<div class="grid cards" markdown>

-   :material-file-document-outline:{ .lg .middle } **Text lists and MikroTik**

    ---

    Plain text lists for scripts, ipset and nftables; MikroTik address lists.

    [:octicons-arrow-right-24: Guide](formats.md)

-   :material-call-split:{ .lg .middle } **macOS & Linux (splitroute)**

    ---

    A command-line tool that keeps Iranian IPs outside your VPN, next to any VPN app.

    [:octicons-arrow-right-24: Guide](splitroute.md)

-   :material-shield-search:{ .lg .middle } **AdGuard Home & Pi-hole**

    ---

    The block lists as DNS blocklists.

    [:octicons-arrow-right-24: Guide](dns-filters.md)

-   :material-magnify:{ .lg .middle } **Check a domain**

    ---

    See whether a domain or IP is blocked, direct or proxied.

    [:octicons-arrow-right-24: Open](check.md)

</div>

Every file and its URL: [File URLs](urls.md). Where the data comes from: [Sources and licenses](sources.md).

## Where the files are hosted

The rule-sets are on the [`release` branch](https://github.com/split-route/routing-rules/tree/release), one folder
per format, rebuilt daily and updated whenever something changed:

```
https://raw.githubusercontent.com/split-route/routing-rules/release/<folder>/<file>
```

The ready-made configs (`shadowrocket.conf`, `karing.json`) are assets of the latest
[GitHub release](https://github.com/split-route/routing-rules/releases/latest):

```
https://github.com/split-route/routing-rules/releases/latest/download/<file>
```

Both hosts may be filtered on some networks in Iran. Apps follow the redirects automatically.

!!! warning "Avoid untrusted GitHub proxy sites"
    They can change the files, and these files decide what goes through your proxy or VPN and what goes direct.

## Tags

Every file is named after a **tag**: a [v2fly](https://github.com/v2fly/domain-list-community) domain list
(`google`, `netflix`, `category-ads-all`, `google@cn`), a country code (`ir`, `us`; IP ranges from
[DB-IP](https://db-ip.com)), or one of this project's own tags. Where an own tag has the same name as an
upstream one, they are merged: `ir` is v2fly's Iranian domains and DB-IP's Iranian ranges plus this project's
sources, and `category-ads-all` is v2fly's ad list plus ours.

### Tags made by this project

| Tag | Contents |
|-----|----------|
| `ir` | Iranian domains (including the `.ir` and `.ایران` TLDs) and IP ranges |
| `category-ads-all` | Ads and trackers, including Iranian ad networks |
| `malware`, `phishing`, `cryptominers` | Block lists (domains, and IP ranges for the first two) |
| `ir-injected` | Iran's DNS block-page addresses (IP ranges) |
| `private` | Local names and private IP ranges |
| `sanctioned` | Sites that refuse Iranian IPs (the default config sends them through the proxy) |
| `social` | Social media domains |
| `nsfw` | Adult content |
| `tracking` | Device and OS telemetry: Apple, Samsung, Xiaomi, Huawei, Vivo, Amazon, LG, Roku, Windows/Office, TikTok. Can break some vendor features. |
| `ads-lite` | About 5k-rule alternative to `category-ads-all` (Iranian ad networks and trackers, Peter Lowe, v2fly) for memory-limited devices |
| `arvancloud`, `parspack`, `derak` | Iranian CDN IP ranges, including their servers abroad (Iranian ranges are already in `ir`) |
| `cloudflare`, `cloudfront`, `fastly`, `gcore` | CDN IP ranges |
| `cdn` | Every CDN list above in one |
| `telegram`, `tor`, `netflix` | Service IP ranges |

`social`, `nsfw`, `tracking`, `ads-lite` and the IP-only tags are not used by the default configs. Add them to your own rules if you want them.

See [File URLs](urls.md) for every format.
