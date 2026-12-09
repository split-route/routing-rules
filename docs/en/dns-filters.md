---
icon: material/shield-search
---

# AdGuard Home and Pi-hole

The block lists are also published as DNS blocklists, for your own DNS filter at home or on a server.

| File | Contents |
|------|----------|
| `adguard/default.txt` | Everything the default configs block: malware, phishing, cryptominers, ads |
| `adguard/<tag>.txt` | One list: `category-ads-all`, `malware`, `phishing`, `cryptominers`, `ads-lite`, `tracking`, `nsfw`, `social` |

They work in AdGuard Home and Pi-hole v6.

## AdGuard Home

**Filters → DNS blocklists → Add blocklist → Add a custom list**, then paste:

```
https://raw.githubusercontent.com/split-route/routing-rules/release/adguard/default.txt
```

## Pi-hole

**Lists** → add the URL, then run **Update Gravity**:

```
https://raw.githubusercontent.com/split-route/routing-rules/release/adguard/default.txt
```

!!! note
    Entries use `||domain^`, which blocks the domain and its subdomains. Regular-expression rules are left out.
    Pi-hole v5 can't read this format; use Pi-hole v6 or AdGuard Home.

Every per-list file: [File URLs](urls.md#adguard-home-and-pi-hole).
