PortableVPN
===========

A WireGuard VPN client for Windows that runs without installation and
without administrator rights. Made for Proton VPN WireGuard files (.conf).

QUICK START
1. Extract this zip to a folder you can write to (Desktop, Documents,
   a USB stick...).
2. Get WireGuard configuration files from Proton VPN:
   https://account.protonvpn.com/downloads -> WireGuard configuration
   (choose a server, press Create, then Download). You get files such as
   NL-FREE-1.conf.
3. Put the .conf files in the "configs" folder, or drag them onto the
   PortableVPN window later.
4. Double-click PortableVPN.exe, choose a server and press Connect.

While connected, Edge, Chrome and Firefox use the VPN automatically: the
proxy setting of your own Windows account points to PortableVPN and is put
back when you disconnect or exit. Other programs can use the proxy
127.0.0.1:1080 (HTTP or SOCKS5) in their own settings.

PortableVPN keeps running in the notification area next to the clock.
Right-click its icon and choose Exit to close it.

If the internet stops working after a crash, start PortableVPN.exe again
(it repairs the proxy setting), or run:  PortableVPN.exe -reset-proxy

BROWSER EXTENSION
The "extensions" folder contains a companion extension for Chrome, Edge and
Firefox: it sends only that browser through the VPN, blocks WebRTC leaks and
lets you connect from the toolbar. See extensions\README.txt.

NOTES
- Windows may show a red or blue warning ("Unknown publisher" / "Windows
  protected your PC") because the program is not digitally signed. It is
  not harmful. Before extracting the zip: right-click it > Properties >
  tick "Unblock" > OK, then extract - the warning usually disappears.
  Otherwise click the small "More info" text in the warning (until then it
  only shows "Don't run"), then "Run anyway". No administrator rights are
  needed. If "Run anyway" never appears, the computer's settings forbid it. If Windows says the app is blocked by your administrator,
  use Proton's official browser extension instead (extensions\README.txt).
- If Windows Firewall asks for network access you may press Cancel:
  the VPN keeps working.
- Your .conf files contain private keys. Do not share them.
- Only WireGuard (.conf) files work. OpenVPN (.ovpn) files need a network
  driver, which needs administrator rights.

--------------------------------------------------------------------------

PortableVPN بالعربية
=====================

برنامج VPN عبر WireGuard لنظام ويندوز، يعمل بدون تثبيت وبدون صلاحيات
المسؤول. مصمَّم لملفات WireGuard ‏(.conf) من Proton VPN.

البدء السريع
1. فك ضغط هذا الملف في مجلد تستطيع الكتابة فيه (سطح المكتب، المستندات،
   فلاشة USB...).
2. احصل على ملفات WireGuard من Proton VPN:
   https://account.protonvpn.com/downloads ثم WireGuard configuration
   (اختر خادمًا، اضغط Create ثم Download). ستحصل على ملفات مثل
   NL-FREE-1.conf.
3. ضع ملفات ‎.conf في مجلد configs، أو اسحبها لاحقًا إلى نافذة البرنامج.
4. شغّل PortableVPN.exe، واختر خادمًا، واضغط «اتصال».

أثناء الاتصال تستخدم متصفحات Edge وChrome وFirefox الـ VPN تلقائيًا:
يتم توجيه إعداد البروكسي الخاص بحسابك في ويندوز إلى PortableVPN، ثم يُعاد
كما كان عند قطع الاتصال أو الخروج. البرامج الأخرى يمكنها استخدام البروكسي
127.0.0.1:1080 (HTTP أو SOCKS5) من إعداداتها.

يبقى البرنامج يعمل في منطقة الإشعارات بجانب الساعة. انقر بالزر الأيمن على
أيقونته واختر «خروج» لإغلاقه.

إذا توقف الإنترنت بعد إغلاق مفاجئ: شغّل PortableVPN.exe مرة أخرى (سيُصلح
إعداد البروكسي)، أو شغّل:  PortableVPN.exe -reset-proxy

إضافة المتصفح
مجلد extensions يحتوي على إضافة مرافقة لمتصفحات Chrome وEdge وFirefox: تمرّر
هذا المتصفح فقط عبر الـ VPN، وتمنع تسريب WebRTC، وتتيح الاتصال من شريط
الأدوات. التفاصيل في extensions\README.txt.

ملاحظات
- قد يظهر تحذير أحمر أو أزرق («ناشر غير معروف» أو «Windows protected your
  PC») لأن البرنامج غير موقّع رقميًا، وهو ليس ضارًا. قبل فك ضغط الملف: انقر
  بالزر الأيمن عليه ← خصائص (Properties) ← فعّل «إلغاء الحظر» (Unblock) ←
  موافق، ثم فك الضغط، وغالبًا يختفي التحذير. أو اضغط النص الصغير «More info»
  (معلومات إضافية) في نافذة التحذير، فهي لا تُظهر إلا «Don't run» حتى تضغطه،
  ثم «Run anyway». لا يحتاج صلاحيات المسؤول. وإذا لم يظهر «Run anyway» أبدًا
  فإعدادات الجهاز تمنع ذلك. وإذا قال ويندوز إن التطبيق محظور
  من المسؤول، استخدم إضافة Proton الرسمية (التفاصيل في extensions\README.txt).
- إذا طلب جدار حماية ويندوز السماح بالوصول للشبكة يمكنك الضغط على «إلغاء»:
  الـ VPN يبقى يعمل.
- ملفات ‎.conf تحتوي على مفاتيح خاصة، لا تشاركها مع أحد.
- تعمل ملفات WireGuard ‏(.conf) فقط. ملفات OpenVPN ‏(.ovpn) تحتاج تعريف شبكة
  وهذا يتطلب صلاحيات المسؤول.
