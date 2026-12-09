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
| `txt/domain/<tag>.txt` | هر خط یک دامنه، بدون پیشوند. هر خط را دامنه و زیردامنه‌هایش حساب کنید. قانون‌های keyword و regex در لیست نیستند |

فایل کشورها برای لیست IP با نام `geoip-<cc>` و برای لیست دامنه با نام `geosite-<cc>` است (`geoip-us`، `geosite-ir`)؛
برچسب‌های دیگر همان نام خود را دارند (`cdn`، `telegram`، `google`).

مثال: بازه‌های IP ایران.

```
https://raw.githubusercontent.com/split-route/routing-rules/release/txt/ip/geoip-ir.txt
```

بازه‌های IPv4 را در `ipset` لود کنید:

```sh
ipset create ir hash:net
curl -fsSL https://raw.githubusercontent.com/split-route/routing-rules/release/txt/ip/geoip-ir.txt | grep -v : | while read -r net; do ipset add ir "$net"; done
```

## MikroTik

`mikrotik/<tag>.rsc` یک اسکریپت RouterOS است که لیست آدرس `<tag>` (IPv4 و IPv6) را با بازه‌های فعلی جایگزین
می‌کند. اجرای دوباره‌اش لیست را آپدیت می‌کند.

```
/tool fetch url="https://raw.githubusercontent.com/split-route/routing-rules/release/mikrotik/geoip-ir.rsc" mode=https
/import file-name=geoip-ir.rsc
```

!!! warning "توجه"
    لیست کشورهای بزرگ صدها هزار بازه دارد و می‌تواند حافظه یک روتر کوچک را پر کند. `ir` حدود سه هزار بازه دارد.

همه فایل‌ها: [لینک فایل‌ها](urls.md#rule-sets).
