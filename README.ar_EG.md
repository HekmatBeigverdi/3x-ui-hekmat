[English](/README.md) | [فارسی](/README.fa_IR.md) | [العربية](/README.ar_EG.md) |  [中文](/README.zh_CN.md) | [Español](/README.es_ES.md) | [Русский](/README.ru_RU.md)

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="./media/3x-ui-dark.png">
    <img alt="3x-ui" src="./media/3x-ui-light.png">
  </picture>
</p>

[![Release](https://img.shields.io/github/v/release/HekmatBeigverdi/3x-ui-hekmat.svg)](https://github.com/HekmatBeigverdi/3x-ui-hekmat/releases)
[![Build](https://img.shields.io/github/actions/workflow/status/HekmatBeigverdi/3x-ui-hekmat/release.yml.svg)](https://github.com/HekmatBeigverdi/3x-ui-hekmat/actions)
[![GO Version](https://img.shields.io/github/go-mod/go-version/HekmatBeigverdi/3x-ui-hekmat.svg)](#)
[![Downloads](https://img.shields.io/github/downloads/HekmatBeigverdi/3x-ui-hekmat/total.svg)](https://github.com/HekmatBeigverdi/3x-ui-hekmat/releases/latest)
[![License](https://img.shields.io/badge/license-GPL%20V3-blue.svg?longCache=true)](https://www.gnu.org/licenses/gpl-3.0.en.html)

**3X-UI** — لوحة تحكم متقدمة مفتوحة المصدر تعتمد على الويب مصممة لإدارة خادم Xray-core. توفر واجهة سهلة الاستخدام لتكوين ومراقبة بروتوكولات VPN والوكيل المختلفة.

> [!IMPORTANT]
> هذا المشروع مخصص للاستخدام الشخصي والاتصال فقط، يرجى عدم استخدامه لأغراض غير قانونية، يرجى عدم استخدامه في بيئة الإنتاج.

كمشروع محسن من مشروع X-UI الأصلي، يوفر 3X-UI استقرارًا محسنًا ودعمًا أوسع للبروتوكولات وميزات إضافية.

## مصادر DAT مخصصة GeoSite / GeoIP

يمكن للمسؤولين إضافة ملفات `.dat` لـ GeoSite وGeoIP من عناوين URL في اللوحة (نفس أسلوب تحديث ملفات الجيو المدمجة). تُحفظ الملفات بجانب ثنائي Xray (`XUI_BIN_FOLDER`، الافتراضي `bin/`) بأسماء ثابتة: `geosite_&lt;alias&gt;.dat` و`geoip_&lt;alias&gt;.dat`.

**التوجيه:** استخدم الصيغة `ext:`، مثل `ext:geosite_myalias.dat:tag` أو `ext:geoip_myalias.dat:tag`، حيث `tag` اسم قائمة داخل ملف DAT (كما في `ext:geoip_IR.dat:ir`).

**الأسماء المحجوزة:** يُقارَن شكل مُطبَّع فقط لمعرفة التحفظ (`strings.ToLower`، `-` → `_`). لا تُعاد كتابة الأسماء التي يدخلها المستخدم أو سجلات قاعدة البيانات؛ يجب أن تطابق `^[a-z0-9_-]+$`. مثلاً `geoip-ir` و`geoip_ir` يصطدمان بنفس الحجز.

## البدء السريع

```
curl -fsSL https://github.com/HekmatBeigverdi/3x-ui-hekmat/releases/latest/download/install.sh -o /tmp/x-ui-hekmat-install.sh
sudo bash /tmp/x-ui-hekmat-install.sh
```

للحصول على الوثائق الكاملة، يرجى زيارة [ويكي المشروع](https://github.com/HekmatBeigverdi/3x-ui-hekmat#readme).

## شكر خاص إلى

- [alireza0](https://github.com/alireza0/)

## الاعتراف

- [Iran v2ray rules](https://github.com/chocolate4u/Iran-v2ray-rules) (الترخيص: **GPL-3.0**): _قواعد توجيه v2ray/xray و v2ray/xray-clients المحسنة مع النطاقات الإيرانية المدمجة وتركيز على الأمان وحظر الإعلانات._
- [Russia v2ray rules](https://github.com/runetfreedom/russia-v2ray-rules-dat) (الترخيص: **GPL-3.0**): _يحتوي هذا المستودع على قواعد توجيه V2Ray محدثة تلقائيًا بناءً على بيانات النطاقات والعناوين المحظورة في روسيا._

Independent Hekmat distribution based on 3X-UI v2.9.1 (original project: MHSanaei/3x-ui, attribution only). GPL-3.0 remains in effect. See [deployment and release instructions](DEPLOYMENT.md).
