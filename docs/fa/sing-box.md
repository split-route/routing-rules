---
icon: material/cube-outline
---

# sing-box

rule-setها با نسخه ۱ قالب ساخته می‌شوند، پس با sing-box نسخه ۱.۸ به بعد و برنامه‌هایی با هسته‌های قدیمی‌تر
(Karing، Hiddify، NekoBox و …) کار می‌کنند. نام فایل‌ها مثل
[SagerNet/sing-geosite](https://github.com/SagerNet/sing-geosite) و
[sing-geoip](https://github.com/SagerNet/sing-geoip) است: `geosite-<tag>.srs` و `geoip-<tag>.srs`. پس کانفیگی که از
آن‌ها استفاده می‌کند فقط با عوض کردن لینک جابه‌جا می‌شود.

## rule-setها را به کانفیگ خودتان اضافه کنید

```json
{
  "route": {
    "rule_set": [
      {
        "tag": "geosite-category-ads-all",
        "type": "remote",
        "format": "binary",
        "url": "https://raw.githubusercontent.com/split-route/routing-rules/release/sing-box/geosite/geosite-category-ads-all.srs",
        "download_detour": "proxy"
      },
      {
        "tag": "geosite-ir",
        "type": "remote",
        "format": "binary",
        "url": "https://raw.githubusercontent.com/split-route/routing-rules/release/sing-box/geosite/geosite-ir.srs",
        "download_detour": "proxy"
      },
      {
        "tag": "geoip-ir",
        "type": "remote",
        "format": "binary",
        "url": "https://raw.githubusercontent.com/split-route/routing-rules/release/sing-box/geoip/geoip-ir.srs",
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

هر فایل `sing-box/geosite/geosite-<tag>.srs` یا `sing-box/geoip/geoip-<tag>.srs` است:

- **geosite**: همه برچسب‌های [v2fly domain-list-community](https://github.com/v2fly/domain-list-community)
  (`google`، `netflix`، `category-ads-all` و …) و برای هر attribute یک لیست جدا (`geosite-google@cn.srs`).
- **geoip**: همه کشورها (`geoip-us`، `geoip-de` و …) از [DB-IP](https://db-ip.com) و `private`.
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
