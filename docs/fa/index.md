---
hide:
  - navigation
  - toc
---

<div class="vr-hero" markdown>

# قوانین مسیریابی

قوانین مسیریابی و کانفیگ‌های آماده برای کلاینت‌های پراکسی و VPN که هر روز از لیست‌های عمومی ساخته
می‌شوند. سایت‌ها و بازه‌های IP داخلی (فعلاً برای **ایران**) مستقیم وصل می‌شوند، سایت‌هایی که IP داخلی را
مسدود می‌کنند از پراکسی عبور می‌کنند، و تبلیغات، ردیاب‌ها، بدافزار، فیشینگ و استخراج‌کننده‌های رمزارز
مسدود می‌شوند. rule-set برای همه برچسب‌های دامنه [v2fly](https://github.com/v2fly/domain-list-community) و همه
کشورها، در قالب sing-box، v2ray/Xray، Shadowrocket، متن ساده و MikroTik، با کانفیگ آماده برای Shadowrocket و Karing.

[:material-rocket-launch-outline: شروع کنید](#pick-your-client){ .md-button .md-button--primary }
[:material-magnify: بررسی دامنه](check.md){ .md-button }
[:material-download: آخرین نسخه](https://github.com/split-route/routing-rules/releases/latest){ .md-button }

</div>

## قوانین چه می‌کنند

```mermaid
flowchart LR
    A([اتصال]) --> B{صفحه مسدودسازی DNS، بدافزار،<br/>فیشینگ، استخراج رمزارز،<br/>تبلیغ یا ردیاب؟}
    B -- بله --> R[مسدود]
    B -- خیر --> C{سایتی که IP ایران<br/>را مسدود می‌کند؟}
    C -- بله --> P[پراکسی]
    C -- خیر --> D{دامنه یا بازه IP<br/>ایرانی؟}
    D -- بله --> X[مستقیم]
    D -- خیر --> P
```

<div class="grid cards" markdown>

-   :material-shield-check-outline:{ .lg .middle } **مسدود**

    ---

    تبلیغات و ردیاب‌ها (از جمله شبکه‌های تبلیغاتی ایرانی)، بدافزار، فیشینگ و استخراج‌کننده‌های رمزارز.

-   :material-earth:{ .lg .middle } **پراکسی**

    ---

    سایت‌هایی که IP ایران را نمی‌پذیرند، و هر چیزی که در لیست سایت‌های ایرانی نیست.

-   :material-home-outline:{ .lg .middle } **مستقیم**

    ---

    سایت‌ها و بازه‌های IP ایران، تا سرویس‌های داخلی سریع بمانند و IP خارجی نبینند.

-   :material-update:{ .lg .middle } **آپدیت روزانه**

    ---

    از v2fly، DB-IP و منابع خود این پروژه ساخته و با sing-box و Xray بررسی می‌شود.

</div>

## کلاینت خود را انتخاب کنید { #pick-your-client }

### برنامه‌ها

کانفیگ آماده در قالب خود برنامه.

<div class="grid cards" markdown>

-   :material-rocket-launch-outline:{ .lg .middle } **Shadowrocket**

    ---

    :material-apple: iOS. فقط یک لینک را ایمپورت کنید.

    [:octicons-arrow-left-24: راهنما](shadowrocket.md)

-   :material-vector-polyline:{ .lg .middle } **Karing**

    ---

    :material-apple: :material-android: :material-microsoft-windows: :material-linux: یک فایل قوانین را ایمپورت کنید.

    [:octicons-arrow-left-24: راهنما](karing.md)

</div>

### هسته‌ها

برای کانفیگ خودتان، یا برنامه‌هایی که rule-set یا فایل geo لود می‌کنند (همین‌طور v2rayN، v2rayNG، Hiddify،
NekoBox و برنامه‌های دیگر مبتنی بر آن‌ها).

<div class="grid cards" markdown>

-   :material-cube-outline:{ .lg .middle } **sing-box**

    ---

    rule-setهای `.srs` برای همه برچسب‌ها، در پوشه‌های `domain/` و `ip/`.

    [:octicons-arrow-left-24: راهنما](sing-box.md)

-   :material-alpha-x-circle-outline:{ .lg .middle } **v2ray / Xray**

    ---

    `geosite.dat` و `geoip.dat` برای کلاینت‌های مبتنی بر Xray.

    [:octicons-arrow-left-24: راهنما](v2ray.md)

</div>

### بیشتر

<div class="grid cards" markdown>

-   :material-file-document-outline:{ .lg .middle } **لیست‌های متنی و MikroTik**

    ---

    لیست‌های متنی ساده برای اسکریپت، ipset و nftables؛ لیست آدرس MikroTik.

    [:octicons-arrow-left-24: راهنما](formats.md)

-   :material-call-split:{ .lg .middle } **macOS و Linux (splitroute)**

    ---

    ابزار خط فرمان که IPهای ایران را بیرون از VPN نگه می‌دارد، کنار هر برنامه VPN.

    [:octicons-arrow-left-24: راهنما](splitroute.md)

-   :material-shield-search:{ .lg .middle } **AdGuard Home و Pi-hole**

    ---

    لیست‌های مسدودسازی به شکل لیست مسدودسازی DNS.

    [:octicons-arrow-left-24: راهنما](dns-filters.md)

-   :material-magnify:{ .lg .middle } **بررسی دامنه**

    ---

    ببینید یک دامنه یا IP مسدود، مستقیم یا از طریق پراکسی است.

    [:octicons-arrow-left-24: باز کردن](check.md)

</div>

همه فایل‌ها و لینک‌هایشان: [لینک فایل‌ها](urls.md). منبع داده‌ها: [منابع و مجوزها](sources.md) (به انگلیسی).

## فایل‌ها کجا منتشر می‌شوند

rule-setها در [شاخه `release`](https://github.com/split-route/routing-rules/tree/release) هستند، با یک پوشه برای
هر قالب. هر روز ساخته می‌شوند و هر بار چیزی عوض شود آپدیت می‌شوند:

```
https://raw.githubusercontent.com/split-route/routing-rules/release/<folder>/<file>
```

کانفیگ‌های آماده (`shadowrocket.conf`، `karing.json`) بخشی از
[آخرین نسخه گیت‌هاب](https://github.com/split-route/routing-rules/releases/latest) هستند:

```
https://github.com/split-route/routing-rules/releases/latest/download/<file>
```

هر دو آدرس ممکن است در برخی شبکه‌های ایران فیلتر باشند. برنامه‌ها هدایت‌ها را خودکار دنبال می‌کنند.

!!! warning "از سایت‌های پراکسی گیت‌هاب ناشناس استفاده نکنید"
    آن‌ها می‌توانند فایل‌ها را تغییر دهند، و این فایل‌ها تعیین می‌کنند چه چیزی از پراکسی یا VPN عبور کند و چه
    چیزی مستقیم برود.

## برچسب‌ها { #tags }

نام هر فایل از یک **برچسب** (tag) می‌آید: یک لیست دامنه [v2fly](https://github.com/v2fly/domain-list-community)
(`google`، `netflix`، `category-ads-all`، `google@cn`)، کد یک کشور (`ir`، `us`؛ بازه‌های IP از
[DB-IP](https://db-ip.com))، یا یکی از برچسب‌های خود این پروژه. اگر برچسب این پروژه همنام برچسب منبع باشد،
ادغام می‌شوند: `ir` دامنه‌های ایرانی v2fly و بازه‌های ایرانی DB-IP است به‌علاوه منابع این پروژه، و
`category-ads-all` لیست تبلیغات v2fly است به‌علاوه لیست ما.

### برچسب‌های این پروژه { #tags-made-by-this-project }

| برچسب | محتوا |
|-------|-------|
| `ir` | دامنه‌ها (از جمله `.ir` و `.ایران`) و بازه‌های IP ایران |
| `category-ads-all` | تبلیغات و ردیاب‌ها، از جمله شبکه‌های تبلیغاتی ایرانی |
| `malware`، `phishing`، `cryptominers` | لیست‌های مسدودسازی (دامنه، و برای دو مورد اول بازه IP هم) |
| `ir-injected` | آدرس‌های صفحه مسدودسازی DNS ایران (بازه IP) |
| `private` | نام‌های محلی و بازه‌های IP خصوصی |
| `sanctioned` | سایت‌هایی که IP ایران را نمی‌پذیرند (کانفیگ پیش‌فرض آن‌ها را از پراکسی می‌فرستد) |
| `social` | دامنه‌های شبکه‌های اجتماعی |
| `nsfw` | محتوای بزرگسالان |
| `tracking` | تله‌متری دستگاه و سیستم‌عامل: Apple، Samsung، Xiaomi، Huawei، Vivo، Amazon، LG، Roku، Windows/Office، TikTok. ممکن است برخی قابلیت‌های سازنده را از کار بیندازد. |
| `ads-lite` | جایگزین حدود ۵ هزار قانونی برای `category-ads-all` (شبکه‌های تبلیغاتی و ردیاب‌های ایرانی، Peter Lowe، v2fly) برای دستگاه‌هایی با حافظه کم |
| `arvancloud`، `parspack`، `derak` | بازه‌های IP شبکه‌های CDN ایرانی، همراه با سرورهای خارج از کشور (بازه‌های ایرانی در `ir` هستند) |
| `cloudflare`، `cloudfront`، `fastly`، `gcore` | بازه‌های IP شبکه‌های CDN |
| `cdn` | همه لیست‌های CDN بالا در یک لیست |
| `telegram`، `tor`، `netflix` | بازه‌های IP سرویس‌ها |

`social`، `nsfw`، `tracking`، `ads-lite` و برچسب‌های فقط IP در کانفیگ‌های پیش‌فرض نیستند. در صورت نیاز آن‌ها را به
قوانین خود اضافه کنید.

همه قالب‌ها در [لینک فایل‌ها](urls.md).
