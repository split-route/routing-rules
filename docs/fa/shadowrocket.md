---
icon: material/rocket-launch-outline
---

# Shadowrocket

## نصب با یک کلیک

روی آیفون یا آیپدی که Shadowrocket روی آن نصب است، روی دکمه بزنید. Shadowrocket باز می‌شود، کانفیگ را
دانلود می‌کند و به آن تغییر می‌دهد.

[:material-rocket-launch: نصب در Shadowrocket](shadowrocket://config/add/https://github.com/split-route/routing-rules/releases/latest/download/shadowrocket.conf){ .md-button .md-button--primary }

سپس در تب **Home** سرور خود را اضافه کنید و **Global Routing** را روی **Config** بگذارید.

!!! note "نکته"
    این دکمه فقط روی دستگاهی کار می‌کند که Shadowrocket روی آن نصب است. کانفیگ در حال استفاده را جایگزین
    می‌کند؛ برای نگه داشتن کانفیگ خودتان فقط خطوط `RULE-SET` موردنظر را به آن اضافه کنید
    ([پایین](#add-a-list)). اگر اتفاقی نیفتاد، مراحل دستی زیر را انجام دهید.

## ایمپورت دستی

1. لینک کانفیگ را کپی کنید:

    ```
    https://github.com/split-route/routing-rules/releases/latest/download/shadowrocket.conf
    ```

2. Shadowrocket ←‏ تب **Config** ←‏ **+** ←‏ لینک را پیست کنید ←‏ **Download**.
3. روی کانفیگ جدید بزنید ←‏ **Use Config**. تیک نشان‌دهنده کانفیگ در حال استفاده است.

    ![تب Config: روی + بزنید، لینک را پیست کنید، Download را بزنید، سپس روی کانفیگ بزنید و Use Config را انتخاب کنید](../assets/img/shadowrocket-import.webp){ width="720" loading=lazy }

4. در تب **Home** سرور خود را اضافه کنید و **Global Routing** را روی **Config** بگذارید.

    ![تب Home: گزینه Global Routing روی Config](../assets/img/shadowrocket-routing.webp){ width="480" loading=lazy }

### آپدیت نگه داشتن

لیست‌ها هر روز تغییر می‌کنند. کانفیگ `update-url` دارد و همه لیست‌ها `RULE-SET` راه دور هستند، پس
لازم نیست دوباره ایمپورت کنید. برای آپدیت فوری، در تب **Config** انگشتتان را چند لحظه روی کانفیگ نگه دارید ←‏ **Update**.

![انگشتتان را روی کانفیگ نگه دارید و Update را بزنید](../assets/img/shadowrocket-update.webp){ width="300" loading=lazy }

## ترتیب قوانین

لیست‌ها در شاخه `release` هستند: `shadowrocket/domain/<tag>.list` و `shadowrocket/ip/<tag>.list`. لیست کشورها با نام `geoip-<cc>` و `geosite-<cc>` است (`shadowrocket/ip/geoip-us.list`).

| # | قانون | عمل |
|---|-------|-----|
| ۱ | `ir-injected` (لیست IP: آدرس‌های صفحه مسدودسازی DNS ایران) | REJECT |
| ۲ | `private` (نام‌های محلی مانند `.lan`، `.local`، `localhost`، صفحه روترها؛ بازه‌های IP خصوصی) | DIRECT |
| ۳ | `malware`، `phishing` (دامنه و IP)، `cryptominers`، `category-ads-all` (دامنه) | REJECT |
| ۴ | `sanctioned` | PROXY |
| ۵ | `DOMAIN-SUFFIX,ir`، `ir` (دامنه‌ها) | DIRECT |
| ۶ | `ir` (بازه‌های IP) | DIRECT |
| ۷ | `GEOIP,IR` | DIRECT |
| ۸ | `FINAL` | PROXY |

Shadowrocket قانون regex ندارد، پس قانون‌های regex در این لیست‌ها نیستند.

## افزودن لیست {#add-a-list}

کانفیگ را ویرایش کنید (**Config** ←‏ انگشتتان را روی کانفیگ نگه دارید ←‏ **Edit Config** ←‏ **Rule**) و یک خط بالای
`FINAL` اضافه کنید. هر برچسبی جواب می‌دهد، از جمله همه لیست‌های دامنه v2fly و همه کشورها. برای مثال:

```
RULE-SET,https://raw.githubusercontent.com/split-route/routing-rules/release/shadowrocket/domain/nsfw.list,REJECT
RULE-SET,https://raw.githubusercontent.com/split-route/routing-rules/release/shadowrocket/ip/telegram.list,PROXY
RULE-SET,https://raw.githubusercontent.com/split-route/routing-rules/release/shadowrocket/domain/netflix.list,PROXY
```

!!! warning "توجه"
    ویرایش محلی با آپدیت کانفیگ از `update-url` از بین می‌رود. برای حفظ تغییرات، کانفیگ خودتان را
    بسازید و فقط با خطوط `RULE-SET` به این لیست‌ها ارجاع دهید.

لینک همه لیست‌ها: [لینک فایل‌ها](urls.md#rule-sets).

## لیست‌های سبک‌تر

iOS حافظه برنامه‌های VPN را محدود می‌کند و `category-ads-all` بزرگ است (حدود ۱۷۰ هزار قانون). به‌جایش از
`ads-lite` استفاده کنید (حدود ۵ هزار قانون از منابع کوچک و دست‌چین‌شده: شبکه‌های تبلیغاتی و ردیاب‌های ایرانی،
لیست Peter Lowe، v2fly): در کانفیگ، خط `category-ads-all.list` را با این خط عوض کنید:

```
RULE-SET,https://raw.githubusercontent.com/split-route/routing-rules/release/shadowrocket/domain/ads-lite.list,REJECT
```

!!! note "نکته"
    کانفیگ پیش‌فرض لیست کامل را استفاده می‌کند. این گزینه روی همه دستگاه‌ها تست نشده؛ اگر برنامه مشکل حافظه
    دارد یا مدام دوباره وصل می‌شود، از آن استفاده کنید.
