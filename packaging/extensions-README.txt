PortableVPN browser extension
=============================

The extension works TOGETHER with PortableVPN.exe (browsers do not let
extensions speak WireGuard themselves). It:
- sends only this browser through the VPN (no Windows setting is changed),
- blocks WebRTC leaks of your real address,
- lets you connect, disconnect and change server from the toolbar,
- has an optional kill switch that blocks the browser while the VPN is off.

CHROME / EDGE / BRAVE / OPERA
1. Open chrome://extensions  (Edge: edge://extensions).
2. Switch on "Developer mode".
3. Click "Load unpacked" and choose the folder  extensions\chrome
   (keep the folder where it is: the browser loads it from there).
4. Pin the PortableVPN icon (puzzle-piece icon -> pin).

FIREFOX
- For a quick try: open about:debugging#/runtime/this-firefox, click
  "Load Temporary Add-on..." and choose  extensions\PortableVPN-firefox.xpi
  (it is removed when Firefox closes).
- To keep it: Firefox only installs add-ons signed by Mozilla. Sign the .xpi
  for free at https://addons.mozilla.org/developers/ ("On your own"
  distribution), then open the signed file in Firefox. Firefox Developer
  Edition, Nightly and ESR can instead set xpinstall.signatures.required to
  false in about:config.
- Firefox asks for access to all websites: this is needed to route them.

USE (all browsers)
Start PortableVPN.exe and click the PortableVPN icon in the browser. The
extension finds the program by itself: there is no code to enter.

WITHOUT PortableVPN.exe
Browsers do not let extensions run WireGuard on their own, so this
extension needs PortableVPN.exe. On a computer where the program cannot
run, use Proton's official "Proton VPN" browser extension from the Chrome
Web Store / Firefox Add-ons instead: it is free for all Proton users and
needs no program and no administrator rights.

Tip: if only this browser should use the VPN, switch off "Use as Windows
proxy" in the PortableVPN dashboard.

VS CODE / ANTIGRAVITY / CURSOR / WINDSURF
portablevpn-vscode-<version>.vsix is a separate extension for code editors.
It does NOT need PortableVPN.exe: it imports your .conf files and runs the
VPN itself, and sends the editor, its AI agent (Antigravity's
language_server, which ignores the Windows proxy setting), language
servers, git and terminals through the VPN.
Install: Extensions view -> "..." menu -> "Install from VSIX..." -> choose
the file. Then click "VPN" in the status bar and import a .conf file.
In Antigravity accept "Reload window" once so that the agent uses the VPN.

--------------------------------------------------------------------------

إضافة المتصفح PortableVPN
=========================

الإضافة تعمل مع برنامج PortableVPN.exe ولا تغني عنه (المتصفحات لا تسمح
للإضافات بتشغيل WireGuard بنفسها). وهي:
- تمرّر هذا المتصفح فقط عبر الـ VPN (بدون تغيير أي إعداد في ويندوز)،
- تمنع تسريب عنوانك الحقيقي عبر WebRTC،
- تتيح الاتصال وقطعه وتغيير الخادم من شريط الأدوات،
- فيها «مفتاح حماية» اختياري يحجب المتصفح عندما يكون الـ VPN متوقفًا.

Chrome / Edge / Brave / Opera
1. افتح chrome://extensions ‏(في Edge: edge://extensions).
2. فعّل «وضع المطوّر» (Developer mode).
3. اضغط «Load unpacked» واختر المجلد  extensions\chrome
   (اترك المجلد في مكانه، فالمتصفح يحمّل الإضافة منه).
4. ثبّت أيقونة PortableVPN في شريط الأدوات (أيقونة قطعة البازل ثم التثبيت).

Firefox
- للتجربة السريعة: افتح about:debugging#/runtime/this-firefox واضغط
  «Load Temporary Add-on...» واختر  extensions\PortableVPN-firefox.xpi
  (تُزال عند إغلاق Firefox).
- للتثبيت الدائم: Firefox لا يثبّت إلا الإضافات الموقّعة من Mozilla. وقّع
  ملف ‎.xpi مجانًا من https://addons.mozilla.org/developers/ (اختر التوزيع
  بنفسك "On your own")، ثم افتح الملف الموقّع في Firefox. أو في إصدارات
  Developer Edition وNightly وESR اجعل xpinstall.signatures.required على false
  من about:config.
- سيطلب Firefox الوصول إلى كل المواقع: هذا ضروري لتوجيهها عبر الـ VPN.

الاستخدام (لكل المتصفحات)
شغّل PortableVPN.exe ثم اضغط أيقونة PortableVPN في المتصفح. الإضافة تجد
البرنامج تلقائيًا: لا يوجد أي رمز لإدخاله.

بدون PortableVPN.exe
المتصفحات لا تسمح للإضافات بتشغيل WireGuard وحدها، لذلك تحتاج هذه الإضافة
إلى PortableVPN.exe. على جهاز لا يعمل فيه البرنامج، استخدم إضافة Proton
الرسمية «Proton VPN» من متجر Chrome أو إضافات Firefox: مجانية لكل مستخدمي
Proton ولا تحتاج أي برنامج ولا صلاحيات مسؤول.

تلميح: إذا أردت أن يستخدم هذا المتصفح فقط الـ VPN، أوقف «استخدامه كبروكسي
لويندوز» من لوحة تحكم PortableVPN.

VS Code / Antigravity / Cursor / Windsurf
الملف portablevpn-vscode-<version>.vsix إضافة منفصلة لمحررات الأكواد، ولا
تحتاج PortableVPN.exe: تستورد ملفات ‎.conf وتشغّل الـ VPN بنفسها، وتمرّر
المحرر ووكيل الذكاء الاصطناعي فيه (برنامج language_server في Antigravity
الذي يتجاهل إعداد البروكسي في ويندوز) وخوادم اللغات وgit والطرفيات عبر
الـ VPN.
التثبيت: قسم Extensions ← قائمة «...» ← «Install from VSIX...» ← اختر
الملف. ثم اضغط «VPN» في شريط الحالة واستورد ملف ‎.conf.
في Antigravity وافق على «إعادة تحميل النافذة» مرة واحدة ليستخدم الوكيل الـ VPN.
