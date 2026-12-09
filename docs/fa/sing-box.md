---
icon: material/cube-outline
---

# sing-box

rule-setها با نسخه ۱ قالب ساخته می‌شوند، پس با sing-box نسخه ۱.۸ به بعد و برنامه‌هایی با هسته‌های قدیمی‌تر
(Karing، Hiddify، NekoBox و …) کار می‌کنند. rule-setهای دامنه در `sing-box/domain/` و rule-setهای IP در
`sing-box/ip/` هستند. فایل کشورها `geosite-<cc>.srs` و `geoip-<cc>.srs` نام دارند (`geoip-us.srs`) و بقیه لیست‌ها
همان نام ساده خودشان را دارند (`google.srs`، `cdn.srs`). این نام‌ها با `sing-geosite` و `sing-geoip` ساگرنت فرق دارد،
چون آنجا همه فایل‌ها پیشوند دارند؛ پس کانفیگی که از آن‌ها استفاده می‌کند لینک‌های جدید می‌خواهد.

## rule-setها را به کانفیگ خودتان اضافه کنید

```json
{
  "route": {
    "rule_set": [
      {
        "tag": "geosite-category-ads-all",
        "type": "remote",
        "format": "binary",
        "url": "https://raw.githubusercontent.com/split-route/routing-rules/release/sing-box/domain/category-ads-all.srs",
        "download_detour": "proxy"
      },
      {
        "tag": "geosite-ir",
        "type": "remote",
        "format": "binary",
        "url": "https://raw.githubusercontent.com/split-route/routing-rules/release/sing-box/domain/geosite-ir.srs",
        "download_detour": "proxy"
      },
      {
        "tag": "geoip-ir",
        "type": "remote",
        "format": "binary",
        "url": "https://raw.githubusercontent.com/split-route/routing-rules/release/sing-box/ip/geoip-ir.srs",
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

rule-setها از طریق `proxy` دانلود (`download_detour`) و خودکار آپدیت می‌شوند.

## برچسب‌ها { #tags }

هر فایل `sing-box/domain/<name>.srs` یا `sing-box/ip/<name>.srs` است. `<name>` همان برچسب است و فقط برای کشورها
پیشوند `geosite-` یا `geoip-` دارد:

- **geosite**: همه برچسب‌های [v2fly domain-list-community](https://github.com/v2fly/domain-list-community)
  (`domain/google.srs`، `domain/category-ads-all.srs` و …) و برای هر attribute یک لیست جدا (`domain/google-cn.srs`).
- **geoip**: همه کشورها (`ip/geoip-us.srs`، `ip/geoip-de.srs` و …) از [DB-IP](https://db-ip.com)، به‌علاوه `ip/private.srs` و لیست‌های فقط IP این پروژه.
- **برچسب‌های این پروژه**: `ir` (دامنه و بازه IP)، `category-ads-all`، `malware`، `phishing`، `cryptominers`،
  `sanctioned`، `social`، `nsfw`، `tracking`، `ads-lite`، لیست‌های CDN و بیشتر. ببینید
  [لینک فایل‌ها](urls.md#rule-sets) و [صفحه اول](index.md#tags-made-by-this-project).

`geosite-ir` و `geoip-ir` همان لیست‌های v2fly و DB-IP هستند که منابع خود این پروژه به آن‌ها اضافه شده، و
`geosite-category-ads-all` لیست تبلیغات v2fly به‌علاوه لیست ماست. `geosite-ir` دامنه‌های `.ir` و `.ایران` را هم
شامل می‌شود.

## تطبیق IPهای ایران

`geoip-ir` فقط با اتصال‌هایی که مستقیم به یک آدرس IP می‌روند تطبیق پیدا می‌کند، مانند `no-resolve` در
Shadowrocket. اگر می‌خواهید دامنه‌ها هم به IP resolve و بر اساس آن تطبیق داده شوند، قبل از قانون `geoip-ir`
قانون `{ "action": "resolve" }` را اضافه کنید؛ این کار آن درخواست‌های DNS را به سرور DNS تنظیم‌شده شما
می‌فرستد.

لینک همه rule-setها: [لینک فایل‌ها](urls.md#rule-sets).
