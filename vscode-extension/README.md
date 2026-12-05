# PortableVPN for VS Code and Antigravity

**WireGuard VPN inside the editor. No installation, no administrator rights.**
[العربية](#العربية)

Import the WireGuard `.conf` files from your **Proton VPN** account (or any WireGuard configuration) and the editor works through the VPN: **VS Code, Antigravity, Cursor, Windsurf**, their **AI agents**, extensions, sign-in, marketplace and terminals.

## Why an extension? PortableVPN.exe already sets the Windows proxy

The Windows proxy setting is only used by programs that ask Windows for it. **Antigravity's AI agent runs in a separate Go program (`language_server`) that ignores it**, so Antigravity kept talking to Google without the VPN. This extension fixes that from inside the editor:

| What | How it is sent through the VPN |
|---|---|
| The editor itself (extensions, marketplace, Copilot / Gemini, sign-in, updates) | `http.proxy` setting, restored when you disconnect |
| Programs the editor starts: **Antigravity's agent (`language_server`)**, language servers, git, debuggers | `HTTP_PROXY` / `HTTPS_PROXY` in their environment |
| New integrated terminals (git, npm, pip, curl…) | `HTTP_PROXY` / `HTTPS_PROXY` |
| *Optional:* everything you start in Windows | Windows **user** environment variables (no admin rights) |

The extension runs its own small engine (WireGuard in user space and a local proxy on `127.0.0.1:1090`), so you don't need PortableVPN.exe. Windows only shows its "unknown publisher" warning for files downloaded through a web browser, and the editor starts the engine itself, so that warning usually doesn't appear.

## Install

1. Download `portablevpn-vscode-….vsix` (Releases / Actions, or the `extensions` folder of the PortableVPN zip).
2. In the editor: **Extensions** view → `…` menu → **Install from VSIX…** → choose the file.
   (Or drag the `.vsix` onto the Extensions view.)

## Use

1. Get configuration files: [account.protonvpn.com/downloads](https://account.protonvpn.com/downloads) → **WireGuard configuration** → choose a server → **Create** → **Download**.
2. Click **VPN** in the status bar → **Import WireGuard .conf file…** (or right-click a `.conf` file in the Explorer → **PortableVPN: Import and connect**).
3. Choose a server. The status bar shows 🛡 and the server name when connected.
4. **Antigravity:** the agent started before the VPN, so the extension offers **Reload window**. Accept once: the VPN stays connected during the reload, and from then on the agent starts with the VPN every time.

The VPN reconnects by itself when you open the editor again. All editor windows share one connection.

## Settings

| Setting | Default | Meaning |
|---|---|---|
| `portableVpn.autoConnect` | on | Reconnect to the last server when the editor starts (if the VPN was on) |
| `portableVpn.routeEditor` | on | Set `http.proxy` while connected |
| `portableVpn.routeProcesses` | on | Proxy variables for programs the editor starts (Antigravity's agent) |
| `portableVpn.routeTerminals` | on | Proxy variables in new terminals |
| `portableVpn.windowsUserEnvironment` | off | Windows only: also set the variables for your Windows user and keep the VPN running after the editor closes, until you disconnect. Antigravity's agent then uses the VPN from its very first request. While the VPN is on but no editor is open (for example after restarting the PC), programs that use these variables cannot connect until you open the editor |
| `portableVpn.killSwitch` | off | Block the editor while the VPN is off or reconnecting, instead of going out without it |
| `portableVpn.serverPort` | `auto` | `auto` (port in the file, then Proton's 443, 88, 1224, 500, 4500), `file`, or a number |
| `portableVpn.proxyPort` | 1090 | Local proxy port (different from PortableVPN.exe's 1080) |

When you disconnect, the editor's `http.proxy` is restored. Programs that still have the proxy variables keep working: the engine sends their traffic out directly, or blocks it if the kill switch is on.

## Limits

- Only traffic that uses the proxy goes through the VPN. Almost everything in the editor does; a program that ignores proxy settings connects directly.
- If Google says *"location not supported"* even through the VPN, the account's country, not the network, is the reason. Choose a server in a supported country.
- If **Smart App Control** or company policy blocks unsigned programs, the engine cannot start. The status bar then shows ⚠ with the reason.
- OpenVPN (`.ovpn`) files are not supported.

---

<div dir="rtl">

## العربية

**VPN عبر WireGuard داخل المحرر، بدون تثبيت وبدون صلاحيات المسؤول.**

استورد ملفات WireGuard ‏(‎.conf) من حسابك في **Proton VPN** (أو أي ملف WireGuard)، فيعمل المحرر عبر الـ VPN: **VS Code وAntigravity وCursor وWindsurf**، ومعها **وكلاء الذكاء الاصطناعي** والإضافات وتسجيل الدخول والمتجر والطرفيات.

### لماذا إضافة؟ ولماذا لا يكفي PortableVPN.exe لـ Antigravity؟

إعداد البروكسي في ويندوز لا تستخدمه إلا البرامج التي تطلبه من ويندوز. **وكيل الذكاء الاصطناعي في Antigravity يعمل في برنامج منفصل مكتوب بلغة Go ‏(`language_server`) ويتجاهل هذا الإعداد**، لذلك بقي Antigravity يتصل بـ Google بدون الـ VPN. هذه الإضافة تحل المشكلة من داخل المحرر:

| ماذا | كيف يمر عبر الـ VPN |
|---|---|
| المحرر نفسه (الإضافات والمتجر وCopilot/Gemini وتسجيل الدخول والتحديثات) | إعداد `http.proxy`، ويُستعاد عند قطع الاتصال |
| البرامج التي يشغّلها المحرر: **وكيل Antigravity ‏(`language_server`)** وخوادم اللغات وgit | المتغيرات `HTTP_PROXY` / `HTTPS_PROXY` |
| الطرفيات الجديدة (git وnpm وpip وcurl…) | `HTTP_PROXY` / `HTTPS_PROXY` |
| *اختياري:* كل ما تشغّله في ويندوز | متغيرات بيئة **مستخدم** ويندوز (بدون صلاحيات المسؤول) |

الإضافة تشغّل محركًا صغيرًا خاصًا بها (WireGuard وبروكسي محلي على `127.0.0.1:1090`)، فلا تحتاج إلى PortableVPN.exe. تحذير ويندوز «ناشر غير معروف» يظهر فقط للملفات المنزّلة عبر المتصفح، والمحرر هو الذي يشغّل المحرك، لذلك لا يظهر هذا التحذير غالبًا.

### التثبيت

1. نزّل الملف `portablevpn-vscode-….vsix` (من Releases أو Actions، أو من مجلد `extensions` داخل ملف PortableVPN المضغوط).
2. في المحرر: قسم **Extensions** ← قائمة `…` ← **Install from VSIX…** ← اختر الملف. (أو اسحب الملف إلى قسم الإضافات.)

### الاستخدام

1. نزّل ملفات الإعداد: [account.protonvpn.com/downloads](https://account.protonvpn.com/downloads) ← **WireGuard configuration** ← اختر خادمًا ← **Create** ← **Download**.
2. اضغط **VPN** في شريط الحالة أسفل النافذة ← **استيراد ملف WireGuard** (أو انقر بالزر الأيمن على ملف `.conf` في المستكشف ← **PortableVPN: استيراد واتصال**).
3. اختر خادمًا. يظهر 🛡 واسم الخادم في شريط الحالة عند الاتصال.
4. **في Antigravity:** الوكيل بدأ قبل الـ VPN، لذلك تعرض الإضافة **إعادة تحميل النافذة**. وافق مرة واحدة: يبقى الـ VPN متصلًا أثناء إعادة التحميل، وبعدها يبدأ الوكيل مع الـ VPN في كل مرة.

يعيد الـ VPN الاتصال تلقائيًا عند فتح المحرر مرة أخرى، وكل نوافذ المحرر تستخدم اتصالًا واحدًا.

### الإعدادات المهمة

- **`portableVpn.windowsUserEnvironment`** (ويندوز، متوقف افتراضيًا): يضبط المتغيرات لمستخدم ويندوز ويُبقي الـ VPN يعمل بعد إغلاق المحرر حتى تقطع الاتصال، فيستخدم وكيل Antigravity الـ VPN من أول طلب. أثناء تفعيل الـ VPN وعدم فتح أي محرر (مثلًا بعد إعادة تشغيل الجهاز) لا تستطيع البرامج التي تستخدم هذه المتغيرات الاتصال حتى تفتح المحرر.
- **`portableVpn.killSwitch`** (مفتاح الحماية): يحجب المحرر عندما يكون الـ VPN متوقفًا أو يعيد الاتصال، بدلًا من الخروج بدونه.
- **`portableVpn.serverPort`**: ‏`auto` (منفذ الملف ثم منافذ Proton 443 و88 و1224 و500 و4500) أو `file` أو رقم.

عند قطع الاتصال يُستعاد إعداد `http.proxy`. والبرامج التي ما زالت تستخدم متغيرات البروكسي تبقى تعمل: يمرّر المحرك اتصالاتها مباشرة، أو يحجبها إذا كان مفتاح الحماية مفعّلًا.

### حدود

- فقط الاتصالات التي تستخدم البروكسي تمر عبر الـ VPN. أغلب ما في المحرر يستخدمه، أما البرامج التي تتجاهل إعدادات البروكسي فتتصل مباشرة.
- إذا قالت Google «الموقع غير مدعوم» حتى عبر الـ VPN، فالسبب بلد الحساب وليس الشبكة. اختر خادمًا في بلد مدعوم.
- إذا منع **Smart App Control** أو سياسة الشركة البرامج غير الموقّعة فلن يعمل المحرك، ويظهر ⚠ في شريط الحالة مع السبب.
- ملفات OpenVPN ‏(‎.ovpn) غير مدعومة.

</div>
