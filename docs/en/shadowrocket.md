---
icon: material/rocket-launch-outline
---

# Shadowrocket

## Install with one tap

On your iPhone or iPad with Shadowrocket installed, tap the button. Shadowrocket opens, downloads the config
and switches to it.

[:material-rocket-launch: Install in Shadowrocket](shadowrocket://config/add/https://github.com/split-route/routing-rules/releases/latest/download/shadowrocket.conf){ .md-button .md-button--primary }

Then, on the **Home** tab, add your server and set **Global Routing** to **Config**.

!!! note
    The button works only on the device where Shadowrocket is installed. It replaces the config in use; to keep
    your own config, add only the `RULE-SET` lines you want to it ([below](#add-a-list)). If nothing happens,
    follow the manual steps below.

## Import manually

1. Copy the config URL:

    ```
    https://github.com/split-route/routing-rules/releases/latest/download/shadowrocket.conf
    ```

2. Shadowrocket → **Config** tab → **+** → paste the URL → **Download**.
3. Tap the new config → **Use Config**. A checkmark marks the config in use.

    ![Config tab: tap +, paste the config URL, tap Download, then tap the config and Use Config](../assets/img/shadowrocket-import.webp){ width="720" loading=lazy }

4. On the **Home** tab, add your server and set **Global Routing** to **Config**.

    ![Home tab: Global Routing set to Config](../assets/img/shadowrocket-routing.webp){ width="480" loading=lazy }

### Keep it updated

The lists change daily. The config includes `update-url` and every rule list is a remote `RULE-SET`, so you
don't need to re-import. To refresh now, long-press the config in the **Config** tab → **Update**.

![Long-press the config and tap Update](../assets/img/shadowrocket-update.webp){ width="300" loading=lazy }

## Rule order

The rule lists are on the `release` branch: `shadowrocket/domain/<tag>.list` and `shadowrocket/ip/<tag>.list`. Lists of countries are named `geoip-<cc>` and `geosite-<cc>` (`shadowrocket/ip/geoip-us.list`).

| # | Rule | Action |
|---|------|--------|
| 1 | `ir-injected` (IP list: Iran's DNS block-page addresses) | REJECT |
| 2 | `private` (local names such as `.lan`, `.local`, `localhost`, router pages; private IP ranges) | DIRECT |
| 3 | `malware`, `phishing` (domains and IPs), `cryptominers`, `category-ads-all` (domains) | REJECT |
| 4 | `sanctioned` | PROXY |
| 5 | `DOMAIN-SUFFIX,ir`, `ir` (domains) | DIRECT |
| 6 | `ir` (IP ranges) | DIRECT |
| 7 | `GEOIP,IR` | DIRECT |
| 8 | `FINAL` | PROXY |

Shadowrocket has no regular-expression rule, so regex entries are left out of these lists.

## Add a list {#add-a-list}

Edit the config (**Config** → long-press the config → **Edit Config** → **Rule**) and add a line above `FINAL`.
Any tag works, including every v2fly domain list and every country. For example:

```
RULE-SET,https://raw.githubusercontent.com/split-route/routing-rules/release/shadowrocket/domain/nsfw.list,REJECT
RULE-SET,https://raw.githubusercontent.com/split-route/routing-rules/release/shadowrocket/ip/telegram.list,PROXY
RULE-SET,https://raw.githubusercontent.com/split-route/routing-rules/release/shadowrocket/domain/netflix.list,PROXY
```

!!! warning
    A local edit is lost when the config updates from `update-url`. To keep your changes, make your own
    config and only reference these lists with `RULE-SET` lines.

All list URLs: [File URLs](urls.md#rule-sets).

## Lighter lists

iOS limits how much memory a VPN app may use, and `category-ads-all` is large (about 170k rules). Use
`ads-lite` (about 5k rules from small curated sources: Iranian ad networks and trackers, Peter Lowe's list,
v2fly) in its place: in the config, replace the `category-ads-all.list` line with

```
RULE-SET,https://raw.githubusercontent.com/split-route/routing-rules/release/shadowrocket/domain/ads-lite.list,REJECT
```

!!! note
    The default config uses the full list. This option hasn't been tested on every device; switch if the app
    reports memory problems or reconnects often.
