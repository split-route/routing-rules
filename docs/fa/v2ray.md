---
icon: material/alpha-x-circle-outline
---

# v2ray / Xray

`geosite.dat` و `geoip.dat` قالب استاندارد v2ray را دارند، پس در Xray، v2ray، v2rayN، v2rayNG و دیگر
برنامه‌های مبتنی بر Xray کار می‌کنند.

این لینک‌ها را به‌عنوان لینک سفارشی فایل‌های geo در برنامه خود تنظیم کنید:

`geosite.dat`

```
https://raw.githubusercontent.com/split-route/routing-rules/release/v2ray/geosite.dat
```

`geoip.dat`

```
https://raw.githubusercontent.com/split-route/routing-rules/release/v2ray/geoip.dat
```

باز کردن این لینک‌ها در مرورگر، فایل‌ها را دانلود می‌کند.

## برچسب‌ها

| فایل | برچسب‌ها |
|------|----------|
| `geosite.dat` | همه برچسب‌های [v2fly domain-list-community](https://github.com/v2fly/domain-list-community) با `@attribute`هایشان (`geosite:google@cn`) و برچسب‌های این پروژه |
| `geoip.dat` | همه کشورها از [DB-IP](https://db-ip.com) (`geoip:ir`، `geoip:us` و …)، به‌علاوه `private` و برچسب‌های این پروژه |

`geosite:ir` و `geoip:ir` همان لیست‌های v2fly و DB-IP هستند که منابع خود این پروژه به آن‌ها اضافه شده، و
`geosite:category-ads-all` لیست تبلیغات v2fly به‌علاوه لیست ماست. برچسب‌های این پروژه شامل `malware`،
`phishing`، `cryptominers`، `sanctioned`، `social`، `nsfw`، `tracking`، `ads-lite`، `cdn`، `cloudflare`،
`telegram`، `tor` و بیشتر هم هست: ببینید [صفحه اول](index.md#tags-made-by-this-project).

!!! warning "قبل از جایگزین کردن فایل‌های geo پیش‌فرض چک کنید"
    `geosite.dat` کپی کامل فایل v2fly است، پس قوانین فعلی کار می‌کنند. `geoip.dat` کشورها و لیست‌های شبکه را
    دارد، ولی همه برچسب‌های فایل پیش‌فرض را ندارد (مثلاً برچسب سرویس‌هایی مثل `geoip:google` ممکن است نباشد).
    برای اینکه فایل‌های پیش‌فرض را نگه دارید و این‌ها را با نام دیگری لود کنید (فقط Xray):

    ```
    ext:iran-geosite.dat:ir
    ext:iran-geoip.dat:ir
    ```

## نمونه مسیریابی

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

به outboundهایی با برچسب `proxy`، `direct` و `block` (blackhole) نیاز دارد. `IPIfNonMatch` دامنه‌هایی را که با
هیچ قانون دامنه‌ای تطبیق پیدا نکردند resolve می‌کند، پس `geoip:ir` سایت‌های ایرانی‌ای را که در `geosite:ir`
نیستند هم پوشش می‌دهد.

## v2rayN / v2rayNG

دو لینک بالا را در تنظیمات برنامه به‌عنوان فایل‌های geo سفارشی بگذارید و بعد قوانین مسیریابی بسازید که از این
برچسب‌ها استفاده کنند، مثل نمونه بالا.
