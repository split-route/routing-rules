---
icon: material/shield-search
---

# AdGuard Home و Pi-hole

لیست‌های مسدودسازی به شکل لیست مسدودسازی DNS هم منتشر می‌شوند، برای فیلتر DNS خودتان در خانه یا روی
سرور.

| فایل | محتوا |
|------|-------|
| `adguard/default.txt` | هر چیزی که کانفیگ‌های پیش‌فرض مسدود می‌کنند: بدافزار، فیشینگ، استخراج رمزارز، تبلیغات |
| `adguard/<tag>.txt` | یک لیست: `category-ads-all`، `malware`، `phishing`، `cryptominers`، `ads-lite`، `tracking`، `nsfw`، `social` |

در AdGuard Home و Pi-hole v6 کار می‌کنند.

## AdGuard Home

**Filters** ←‏ **DNS blocklists** ←‏ **Add blocklist** ←‏ **Add a custom list** و سپس این را پیست کنید:

```
https://raw.githubusercontent.com/split-route/routing-rules/release/adguard/default.txt
```

## Pi-hole

**Lists** ←‏ لینک را اضافه کنید و سپس **Update Gravity** را اجرا کنید:

```
https://raw.githubusercontent.com/split-route/routing-rules/release/adguard/default.txt
```

!!! note "نکته"
    ورودی‌ها از `||domain^` استفاده می‌کنند که دامنه و زیردامنه‌هایش را مسدود می‌کند. قانون‌های regex در لیست
    نیستند. Pi-hole v5 این قالب را نمی‌خواند؛ از Pi-hole v6 یا AdGuard Home استفاده کنید.

همه فایل‌های هر لیست: [لینک فایل‌ها](urls.md#adguard-home-and-pi-hole).
