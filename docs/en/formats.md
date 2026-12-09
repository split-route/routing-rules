---
icon: material/file-document-outline
---

# Text lists and MikroTik

Every tag is also published as a plain text list, and every IP tag as a MikroTik script. They are on the
`release` branch, one file per tag.

## Text lists

| File | Contents |
|------|----------|
| `txt/ip/<tag>.txt` | One IP range per line, IPv4 and IPv6 |
| `txt/domain/<tag>.txt` | One rule per line in [v2fly syntax](https://github.com/v2fly/domain-list-community#syntax): `domain:` (the domain and its subdomains), `full:` (exactly that domain), `keyword:`, `regexp:` |

Example: the Iranian IP ranges.

```
https://raw.githubusercontent.com/split-route/routing-rules/release/txt/ip/ir.txt
```

Load the IPv4 ranges into an `ipset`:

```sh
ipset create ir hash:net
curl -fsSL https://raw.githubusercontent.com/split-route/routing-rules/release/txt/ip/ir.txt | grep -v : | while read -r net; do ipset add ir "$net"; done
```

## MikroTik

`mikrotik/<tag>.rsc` is a RouterOS script that replaces the address list `<tag>` (IPv4 and IPv6) with the
current ranges. Running it again updates the list.

```
/tool fetch url="https://raw.githubusercontent.com/split-route/routing-rules/release/mikrotik/ir.rsc" mode=https
/import file-name=ir.rsc
```

!!! warning
    Lists of large countries have hundreds of thousands of ranges and can exhaust a small router's memory.
    `ir` has about three thousand.

All files: [File URLs](urls.md#rule-sets).
