# Routing Rules

Rule-sets for proxy and VPN clients, rebuilt daily by GitHub Actions from [v2fly](https://github.com/v2fly/domain-list-community)
domain lists, [DB-IP](https://db-ip.com) country IP ranges and this project's own sources. Currently built for
**Iran**; the pipeline is country-agnostic.
Inspired by [Chocolate4U/Iran-v2ray-rules](https://github.com/Chocolate4U/Iran-v2ray-rules) and
[Chocolate4U/Iran-sing-box-rules](https://github.com/Chocolate4U/Iran-sing-box-rules).

- **Every tag, every format**: all v2fly domain tags (with `@attributes`) and all countries, plus this project's own
  tags. Where a tag has the same name upstream, the project's sources are merged into it: `ir` is v2fly's and
  DB-IP's Iranian data plus ours, `category-ads-all` is v2fly's ad list plus ours.
- **Ready-made configs** for Shadowrocket and Karing: block ads, trackers (including Iranian ad networks), malware,
  phishing, cryptominers and Iran's DNS block-page addresses; proxy sites that refuse Iranian IPs; direct for Iranian
  domains and IP ranges; everything else through the tunnel.

**Outputs.** Rule-sets are on the `release` branch, one folder per format (`<tag>` is a v2fly tag, a country code or
one of ours; `<name>` is the tag, with a `geosite-` or `geoip-` prefix only for countries):

| Folder | Files |
|--------|-------|
| `sing-box/` | `domain/<name>.srs`, `ip/<name>.srs` |
| `shadowrocket/` | `domain/<tag>.list`, `ip/<tag>.list` |
| `txt/` | `domain/<tag>.txt` (bare domains), `ip/<tag>.txt` |
| `v2ray/` | `geosite.dat`, `geoip.dat` |
| `mikrotik/` | `<tag>.rsc` address lists |
| `adguard/` | `default.txt`, `<tag>.txt` DNS blocklists |

The configs (`shadowrocket.conf`, `karing.json`) are assets of the latest GitHub release.
[`splitroute`](https://github.com/split-route/splitroute) for macOS and Linux keeps Iranian IPs outside any VPN.

## Documentation

Setup guides, every file URL and the full source list: **https://split-route.github.io/routing-rules/**

## How it works

`cmd/build` reads [`sources.yaml`](sources.yaml). It downloads `dlc.dat` (checked against its published sha256) and the
monthly DB-IP file, falling back to the last good copy if either fails, then fetches, parses and normalizes our own
sources and merges them into the upstream tags. It runs safety checks before writing anything: count floors on the
upstream data, no empty lists, the allowlist, and known answers (`data/canaries.txt`). Outputs are byte-deterministic
and never committed to `main`.

CI compiles the sing-box rule-sets with the `sing-box` CLI, loads the `.dat` files in Xray, checks the known answers
against the compiled rule-sets, and force-pushes the whole tree as one commit to the `release` branch, only when its
`SHA256SUMS` changed (`scripts/publish-branch.sh`). The configs become a new GitHub release only when they change.

```sh
go test ./...
go run ./cmd/build                                        # also regenerates docs/en/urls.md and docs/en/sources.md
pip install -r requirements-docs.txt && mkdocs serve      # preview the docs (English and Persian)
```

To add a source, add an entry to `sources.yaml`; the format is documented at the top of that file.
Hand-maintained lists live in [`data/`](data): [`allowlist.txt`](data/allowlist.txt) (domains that must never
be blocked), [`ir-ads.txt`](data/ir-ads.txt) (Iranian ad networks to always block),
[`ir-injected.txt`](data/ir-injected.txt) (Iran's DNS block-page addresses) and
[`private.txt`](data/private.txt) (private and special-use IP ranges).

## Verifying files

Every file on the `release` branch is listed in
[`SHA256SUMS`](https://raw.githubusercontent.com/split-route/routing-rules/release/SHA256SUMS). Each release file carries
a signed build provenance attestation from this repository's GitHub Actions workflow:

```sh
gh attestation verify shadowrocket.conf --repo split-route/routing-rules
```

Tool versions used for validation (sing-box, Xray), GitHub Actions, Go modules and the docs
dependencies are kept up to date by [Renovate](renovate.json).

## License

The code is licensed under [GPL-3.0](LICENSE).

The generated lists are derived from third-party data and keep their upstream licenses. Some of those are
GPL-3.0 (hagezi, AdGuard) and AGPL-3.0 (PersianBlocker). Attribution:

- Country IP ranges: [IP Geolocation by DB-IP](https://db-ip.com) (CC BY 4.0).
- Domain lists: [v2fly/domain-list-community](https://github.com/v2fly/domain-list-community) (MIT),
  [bootmortis/iran-hosted-domains](https://github.com/bootmortis/iran-hosted-domains), and the other sources listed on the
  [sources page](https://split-route.github.io/routing-rules/sources/).
- Iranian IP ranges also from [RIPEstat](https://stat.ripe.net).
