---
icon: material/file-document-outline
---

# لیست‌های متنی و MikroTik

هر برچسب به شکل لیست متنی ساده و هر برچسب IP به شکل اسکریپت MikroTik هم منتشر می‌شود. همه در شاخه `release`
هستند، برای هر برچسب یک فایل.

## لیست‌های متنی

| فایل | محتوا |
|------|-------|
| `txt/ip/<tag>.txt` | هر خط یک بازه IP، هم IPv4 هم IPv6 |
| `txt/domain/<tag>.txt` | هر خط یک قانون با [نحو v2fly](https://github.com/v2fly/domain-list-community#syntax): `domain:` (دامنه و زیردامنه‌هایش)، `full:` (فقط همان دامنه)، `keyword:`، `regexp:` |

مثال: بازه‌های IP ایران.

```
https://raw.githubusercontent.com/split-route/routing-rules/release/txt/ip/ir.txt
```

بازه‌های IPv4 را در `ipset` لود کنید:

```sh
ipset create ir hash:net
curl -fsSL https://raw.githubusercontent.com/split-route/routing-rules/release/txt/ip/ir.txt | grep -v : | while read -r net; do ipset add ir "$net"; done
```

## MikroTik

`mikrotik/<tag>.rsc` یک اسکریپت RouterOS است که لیست آدرس `<tag>` (IPv4 و IPv6) را با بازه‌های فعلی جایگزین
می‌کند. اجرای دوباره‌اش لیست را آپدیت می‌کند.

```
/tool fetch url="https://raw.githubusercontent.com/split-route/routing-rules/release/mikrotik/ir.rsc" mode=https
/import file-name=ir.rsc
```

!!! warning "توجه"
    لیست کشورهای بزرگ صدها هزار بازه دارد و می‌تواند حافظه یک روتر کوچک را پر کند. `ir` حدود سه هزار بازه دارد.

همه فایل‌ها: [لینک فایل‌ها](urls.md#rule-sets).
