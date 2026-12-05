<div align="center">

<img src="docs/icon.png" width="96" alt="">

# PortableVPN

**WireGuard VPN for Windows — no installation, no administrator rights**
**VPN عبر WireGuard لويندوز — بدون تثبيت وبدون صلاحيات المسؤول**

[العربية](#العربية) · [English](#english)

<img src="docs/screenshot-ar.png" width="49%" alt="لوحة التحكم بالعربية"> <img src="docs/screenshot-en.png" width="49%" alt="Dashboard in English">

</div>

---

<div dir="rtl">

## العربية

**PortableVPN** برنامج VPN محمول لويندوز يشغّل ملفات **WireGuard ‏(‎.conf)** التي تنزّلها من حسابك في **Proton VPN**، ويعمل **بدون تثبيت وبدون صلاحيات المسؤول (Administrator)**، ومن أي مجلد أو فلاشة USB.

### كيف يعمل بدون صلاحيات المسؤول؟

برامج الـ VPN العادية تثبّت كرت شبكة افتراضيًا (TAP أو Wintun)، وهذا يحتاج صلاحيات المسؤول. أما PortableVPN فيشغّل بروتوكول WireGuard وطبقة TCP/IP كاملة (gVisor) **داخل البرنامج نفسه**، ويقدّم النفق كـ**بروكسي محلي** على العنوان `127.0.0.1:1080`. ولكي تستخدمه المتصفحات تلقائيًا يغيّر فقط **إعداد البروكسي الخاص بحسابك أنت** في ويندوز (وهو إعداد يحق لأي مستخدم تغييره)، ثم يعيده كما كان عند قطع الاتصال.

```
المتصفح / تيليجرام / أي برنامج
        │  بروكسي HTTP أو SOCKS5 على 127.0.0.1:1080
        ▼
 PortableVPN.exe ── WireGuard (UDP) ──► خادم Proton VPN ──► الإنترنت
```

### المزايا

- ملف exe واحد (حوالي 11 ميغابايت)، بدون تثبيت أو تعريفات أو صلاحيات مسؤول، والإعدادات تُحفظ بجانب البرنامج (محمول بالكامل).
- استيراد ملفات WireGuard من Proton بالسحب والإفلات، مع عرض اسم الخادم والدولة و«مجاني» و Secure Core.
- منفذ واحد يعمل كبروكسي HTTP و HTTPS و SOCKS5 (مع UDP) و SOCKS4a.
- تفعيل بروكسي ويندوز تلقائيًا أثناء الاتصال وإرجاعه عند قطع الاتصال أو الخروج أو إطفاء الجهاز، وحتى بعد إغلاق مفاجئ (عند التشغيل التالي).
- استعلامات DNS تمر داخل النفق (خادم DNS الخاص بـ Proton)، فلا يحدث تسريب DNS للبرامج التي تستخدم البروكسي.
- إذا كان المنفذ 51820 محجوبًا، يجرّب تلقائيًا منافذ Proton الأخرى (443 و88 و1224 و500 و4500) ويتذكر المنفذ الذي نجح.
- إعادة اتصال تلقائية إذا توقف الخادم عن الرد. وأثناء انقطاع الـ VPN يتوقف مرور المتصفح بدلًا من أن يخرج مباشرة بدون حماية.
- أيقونة بجانب الساعة (خضراء عند الاتصال)، ولوحة تحكم بالعربية والإنجليزية مع وضع داكن، وعرض عنوان IP العام والسرعة.
- **إضافة لمتصفحات Chrome وEdge وFirefox**: تمرّر المتصفح عبر الـ VPN، وتمنع تسريب WebRTC، وفيها مفتاح حماية، وتتيح الاتصال من شريط الأدوات.

### طريقة الاستخدام

1. نزّل ملف `PortableVPN-…-windows-x64.zip` من صفحة Releases (أو من Actions) وفك ضغطه في أي مجلد.
2. احصل على ملفات الإعداد من Proton:
   [account.protonvpn.com/downloads](https://account.protonvpn.com/downloads) ← **WireGuard configuration** ← اكتب اسمًا، اختر خادمًا، اضغط **Create** ثم **Download**.
3. ضع ملفات `‎.conf` في مجلد `configs` بجانب البرنامج، أو اسحبها إلى نافذة البرنامج. (الملفات التي تضعها بجانب `PortableVPN.exe` مباشرةً تُنقل تلقائيًا إلى مجلد `configs`.)
4. شغّل `PortableVPN.exe`، اختر خادمًا، واضغط **اتصال**.

> وإذا ظهرت رسالة من جدار الحماية يمكنك الضغط على **إلغاء** والبرنامج يبقى يعمل.

### تحذير ويندوز عند التشغيل («ناشر غير معروف» أو «Windows protected your PC»)

يظهر هذا التحذير، بالأحمر أو الأزرق، لأن الملف **غير موقّع رقميًا** وجديد على ويندوز، وليس لأنه ضار؛ وكود البرنامج كله موجود في هذا المستودع. بدون صلاحيات مسؤول:

1. **قبل فك الضغط**: انقر بالزر الأيمن على ملف zip ← **خصائص (Properties)** ← فعّل **إلغاء الحظر (Unblock)** ← موافق، ثم فك الضغط. هذا يزيل علامة «تم تنزيله من الإنترنت»، وغالبًا يختفي التحذير.
2. أو في نافذة التحذير اضغط النص الصغير **More info** (معلومات إضافية) فوق الزر؛ النافذة لا تُظهر إلا **Don't run** حتى تضغطه، وبعدها يظهر زر **Run anyway** (تشغيل على أي حال).

إذا لم يظهر **Run anyway** حتى بعد الضغط على **More info**، فإعدادات الجهاز تمنع تجاوز التحذير (شائع في أجهزة العمل والجامعات)، ولا يملك السماح به إلا مسؤول الجهاز.

إذا قال ويندوز إن التطبيق **محظور من المسؤول**، أو منعه Smart App Control، أو حذفه برنامج الحماية، فلا يمكن السماح به بدون صلاحيات مسؤول؛ استخدم عندها إضافة Proton الرسمية (انظر قسم إضافة المتصفح). إزالة التحذير نهائيًا للجميع تحتاج توقيع البرنامج بشهادة توقيع كود (مدفوعة وتتطلب التحقق من هوية المطوّر).

### استخدام البروكسي في برامج أخرى

| البرنامج | الإعداد |
|---|---|
| Edge / Chrome | تلقائي عند تفعيل «استخدامه كبروكسي لويندوز» |
| Firefox | تلقائي (الإعداد الافتراضي «استخدام إعدادات بروكسي النظام») |
| Telegram Desktop | الإعدادات ← متقدم ← نوع الاتصال ← بروكسي مخصص ← SOCKS5، العنوان `127.0.0.1`، المنفذ `1080` |
| برامج تدعم PAC | `http://127.0.0.1:1080/proxy.pac` |

### إضافة المتصفح (Chrome وEdge وFirefox)

المتصفحات لا تسمح للإضافات بفتح اتصالات UDP، لذلك لا تستطيع أي إضافة تشغيل WireGuard وحدها. إضافة PortableVPN **تعمل مع البرنامج**:

- تمرّر **هذا المتصفح فقط** عبر الـ VPN من خلال إعداد البروكسي الخاص بالمتصفح، بدون تغيير أي إعداد في ويندوز.
- تمنع تسريب عنوانك الحقيقي عبر **WebRTC**.
- تتيح الاتصال وقطعه وتغيير الخادم من أيقونة شريط الأدوات، وتُظهر الحالة على الأيقونة.
- **مفتاح حماية** اختياري: يحجب المتصفح عندما يكون الـ VPN متوقفًا، فلا يخرج شيء بدون حماية.

<img src="docs/extension-ar.png" width="480" alt="نافذة الإضافة بالعربية">

**التثبيت** (الملفات في مجلد `extensions` داخل ملف zip، والتفاصيل في `extensions\README.txt`):

- **Chrome / Edge**: افتح `chrome://extensions` (أو `edge://extensions`) ← فعّل **Developer mode** ← **Load unpacked** ← اختر المجلد `extensions\chrome`.
- **Firefox**: للتجربة افتح `about:debugging#/runtime/this-firefox` ← **Load Temporary Add-on** ← اختر `PortableVPN-firefox.xpi` (تُزال عند إغلاق Firefox). للتثبيت الدائم يجب توقيع الملف مجانًا من [addons.mozilla.org](https://addons.mozilla.org/developers/).

**الاستخدام**: شغّل PortableVPN.exe ثم اضغط أيقونة الإضافة؛ تجد البرنامج تلقائيًا بدون أي رمز. المواقع لا تستطيع استخدام واجهة الإضافة، لأن البرنامج لا يقبلها إلا من إضافات المتصفح.

**بدون البرنامج**: إذا كان PortableVPN.exe لا يعمل على جهاز ما، فإضافة Proton الرسمية **Proton VPN** (من متجر Chrome أو إضافات Firefox) مجانية لكل مستخدمي Proton منذ أغسطس 2024، ولا تحتاج أي برنامج ولا صلاحيات مسؤول؛ في الخطة المجانية تختار Proton الخادم.

### إضافة VS Code وAntigravity (ولماذا لا يتأثر Antigravity بالبرنامج)

وكيل الذكاء الاصطناعي في **Antigravity** يعمل في برنامج منفصل مكتوب بلغة Go ‏(`language_server`) **يتجاهل إعداد البروكسي في ويندوز**، لذلك لا يتأثر بـ PortableVPN.exe. الحل هو إضافة المحرر **PortableVPN** (ملف `portablevpn-vscode-….vsix` في مجلد `extensions`):

- تستورد ملفات WireGuard ‏(‎.conf) وتشغّل الـ VPN بنفسها (محرك صغير بداخلها، **بدون** PortableVPN.exe وبدون صلاحيات المسؤول).
- تمرّر المحرر نفسه (إعداد `http.proxy`)، و**وكيل Antigravity** وخوادم اللغات وgit (عبر `HTTP_PROXY`/`HTTPS_PROXY`)، والطرفيات.
- تعمل في VS Code وAntigravity وCursor وWindsurf وVSCodium.

**التثبيت**: في المحرر ← **Extensions** ← قائمة `…` ← **Install from VSIX…** ← اختر الملف. ثم اضغط **VPN** في شريط الحالة ← استيراد ملف ‎.conf ← اختر خادمًا. في Antigravity وافق على **إعادة تحميل النافذة** مرة واحدة ليستخدم الوكيل الـ VPN. التفاصيل في [vscode-extension/README.md](vscode-extension/README.md).

### حدود يجب معرفتها

- **فقط البرامج التي تستخدم البروكسي تمر عبر الـ VPN.** البرامج التي تتجاهل إعدادات البروكسي (كثير من الألعاب وبعض برامج التحديث وأوامر ping) تتصل مباشرة. هذا هو ثمن العمل بدون صلاحيات المسؤول.
- **WebRTC في المتصفحات** قد يكشف عنوانك الحقيقي للمواقع. إضافة PortableVPN تمنع ذلك تلقائيًا؛ وبدونها استخدم إضافة **WebRTC Network Limiter** (من Google، ابحث عنها في متجر Chrome) واختر «Use my proxy server»، أو في Firefox اجعل `media.peerconnection.enabled` على `false`.
- ملفات OpenVPN ‏(‎.ovpn) غير مدعومة لأنها تحتاج تعريف شبكة.
- إذا كانت سياسة الشركة (Group Policy) تقفل إعداد البروكسي، اضبط البروكسي يدويًا داخل كل برنامج.

### حل المشاكل

- **«لم يرد الخادم»**: الشبكة تحجب الـ VPN، أو الخادم مشغول، أو أن هذا الملف حُذف من حسابك في Proton (كل ملف مسجّل في حسابك). جرّب خادمًا آخر أو منفذًا آخر من الإعدادات.
- **توقف الإنترنت بعد إغلاق مفاجئ**: شغّل البرنامج مرة أخرى أو شغّل `PortableVPN.exe -reset-proxy`، أو أوقف «استخدام خادم وكيل» من إعدادات ويندوز ← الشبكة والإنترنت ← الوكيل.
- **السجل**: من لوحة التحكم ← السجل، أو الملف `data\portablevpn.log` (لا يُكتب فيه أي مفتاح خاص).

### الخصوصية والأمان

- المفاتيح الخاصة في ملفات `‎.conf` لا تغادر جهازك، ولا تُكتب في السجل. لا ترفع هذه الملفات إلى GitHub (ملف `.gitignore` يمنع ذلك).
- لوحة التحكم تعمل على `127.0.0.1` فقط، وتحتاج مفتاحًا عشوائيًا في الرابط ورمزًا سريًا لكل عملية، فلا تستطيع المواقع الأخرى التحكم بها.
- بعد الاتصال يتم فحص عنوان IP العام عبر `www.cloudflare.com/cdn-cgi/trace` من داخل الـ VPN.

</div>

---

## English

**PortableVPN** is a portable WireGuard VPN client for Windows. It runs the **WireGuard `.conf` files from your Proton VPN account** (or any standard WireGuard configuration) **without installation and without administrator rights**, from any folder or USB stick.

### How it works without admin rights

Normal VPN apps install a virtual network adapter (TAP/Wintun), which requires administrator rights. PortableVPN runs the WireGuard protocol and a complete TCP/IP stack (gVisor) **inside the program** and offers the tunnel as a **local proxy** on `127.0.0.1:1080`. To make browsers use it automatically it only changes **the current user's proxy setting** (the same switch as *Settings → Network & Internet → Proxy*, which every user may change) and puts it back afterwards.

```
Browser / Telegram / any program
        │  HTTP or SOCKS5 proxy on 127.0.0.1:1080
        ▼
 PortableVPN.exe ── WireGuard (UDP) ──► Proton VPN server ──► Internet
```

### Features

- One ~11 MB exe; no installer, no driver, no admin rights; settings live next to the program (fully portable).
- Imports Proton WireGuard files by drag and drop; shows server name, country, *Free* and *Secure Core*.
- One port speaks HTTP, HTTPS (CONNECT), SOCKS5 (including UDP) and SOCKS4a.
- Switches the Windows proxy on while connected and restores it on disconnect, exit, log-off/shutdown, and after a crash (on the next start).
- DNS is resolved inside the tunnel (Proton's DNS server): no DNS leaks for proxied programs.
- When UDP port 51820 is blocked it automatically tries Proton's other WireGuard ports (443, 88, 1224, 500, 4500) and remembers the one that worked.
- Reconnects automatically when the server stops answering; while the VPN is down, browser traffic stops instead of leaking around it.
- Tray icon (green when connected), Arabic/English dashboard with dark mode, public IP and throughput.
- **Browser extension for Chrome, Edge and Firefox**: routes the browser through the VPN, blocks WebRTC leaks, optional kill switch, connect from the toolbar.

### Usage

1. Download `PortableVPN-…-windows-x64.zip` from Releases (or the build artifacts under Actions) and extract it anywhere.
2. Get configuration files: [account.protonvpn.com/downloads](https://account.protonvpn.com/downloads) → **WireGuard configuration** → name the key, choose a server → **Create** → **Download**.
3. Put the `.conf` files in the `configs` folder next to the program, or drag them onto the window. (`.conf` files placed right next to `PortableVPN.exe` are moved into `configs` automatically.)
4. Run `PortableVPN.exe`, choose a server, press **Connect**.

> If Windows Firewall asks, you can press **Cancel**; the VPN still works.

### Windows warning when starting ("Unknown publisher" / "Windows protected your PC")

Windows shows this warning, in red or blue, because the program is **not digitally signed** and is new to Windows, not because it is harmful; all of its source code is in this repository. Without admin rights:

1. **Before extracting**: right-click the zip → **Properties** → tick **Unblock** → OK, then extract. This removes the "downloaded from the internet" mark and the warning usually disappears.
2. Or click the small **More info** text above the button in the warning: the dialog only shows **Don't run** until you do, then **Run anyway** appears.

If **Run anyway** does not appear even after **More info**, the computer's settings forbid skipping the warning (common on work and school PCs), and only its administrator can allow the program.

If Windows says the app is **blocked by your administrator**, Smart App Control blocks it, or the antivirus removes it, it cannot be allowed without admin rights: use Proton's official browser extension instead (see *Browser extension*). Removing the warning for everyone requires signing the program with a code-signing certificate (paid, and the developer's identity must be verified).

| Program | Setting |
|---|---|
| Edge / Chrome | automatic while "Use as Windows proxy" is on |
| Firefox | automatic (default "Use system proxy settings") |
| Telegram Desktop | Settings → Advanced → Connection type → Use custom proxy → SOCKS5, `127.0.0.1`, port `1080` |
| curl | `curl -x socks5h://127.0.0.1:1080 https://example.com` |
| PAC-capable programs | `http://127.0.0.1:1080/proxy.pac` |

### Browser extension (Chrome, Edge, Firefox)

Browsers do not let extensions open UDP sockets, so no extension can run WireGuard on its own. The PortableVPN extension **works together with the program**:

- sends **only that browser** through the VPN, using the browser's own proxy setting (no Windows setting is changed);
- blocks **WebRTC** leaks of your real address;
- connect, disconnect and switch servers from the toolbar; the icon shows the state;
- optional **kill switch** that blocks the browser while the VPN is off.

<img src="docs/extension-en.png" width="720" alt="Extension popup: connected, kill switch, program not running">

**Install** (files in the `extensions` folder of the zip, details in `extensions\README.txt`):

- **Chrome / Edge**: `chrome://extensions` (or `edge://extensions`) → enable **Developer mode** → **Load unpacked** → choose `extensions\chrome`.
- **Firefox**: to try it, `about:debugging#/runtime/this-firefox` → **Load Temporary Add-on** → choose `PortableVPN-firefox.xpi` (removed when Firefox closes). For a permanent install the file must be signed (free) at [addons.mozilla.org](https://addons.mozilla.org/developers/).

**Use**: start PortableVPN.exe and click the extension's icon; it finds the program by itself, with no code to enter. Websites cannot use the extension's API: the program only accepts it from browser extensions.

**Without the program**: if PortableVPN.exe cannot run on a computer, Proton's official **Proton VPN** browser extension (Chrome Web Store / Firefox Add-ons) has been free for all Proton users since August 2024 and needs no program and no admin rights; on the free plan Proton picks the server.

### VS Code and Antigravity extension (and why Antigravity ignored the program)

**Antigravity's** AI agent runs in a separate Go program (`language_server`) that **ignores the Windows proxy setting**, so PortableVPN.exe does not affect it. Use the **PortableVPN editor extension** instead (`portablevpn-vscode-….vsix` in the `extensions` folder):

- imports WireGuard `.conf` files and runs the VPN itself (a small engine inside it, **no** PortableVPN.exe, no admin rights);
- sends the editor (`http.proxy`), **Antigravity's agent**, language servers and git (`HTTP_PROXY`/`HTTPS_PROXY`) and terminals through the VPN;
- works in VS Code, Antigravity, Cursor, Windsurf and VSCodium.

**Install**: Extensions view → `…` → **Install from VSIX…** → choose the file. Then click **VPN** in the status bar → import a `.conf` → choose a server. In Antigravity accept **Reload window** once so the agent starts with the VPN. Details: [vscode-extension/README.md](vscode-extension/README.md).

### Command line

| Option | Meaning |
|---|---|
| `-connect NAME` | connect at start (file name or server name, e.g. `NL-FREE#1`) |
| `-hidden` | do not open the dashboard at start |
| `-reset-proxy` | restore the Windows proxy setting and exit |
| `-data DIR`, `-configs DIR` | use other folders |
| `-ui-port N` | dashboard port (default 47800) |

Tip: put a shortcut to `PortableVPN.exe -hidden -connect NL-FREE#1` into `shell:startup` to connect at log-on.

### Limitations

- **Only programs that use the proxy go through the VPN.** Programs that ignore proxy settings (many games, some updaters, `ping`) connect directly. That is the price of not needing admin rights.
- **WebRTC** in browsers can reveal your real address. The PortableVPN extension blocks this automatically; without it, use Google's **WebRTC Network Limiter** extension from the Chrome Web Store ("Use my proxy server"), or set `media.peerconnection.enabled` to `false` in Firefox.
- OpenVPN (`.ovpn`) files are not supported: they need a network driver.
- If a company group policy locks the proxy setting, configure the proxy in each program instead.

### Troubleshooting

- **"The server did not answer"**: the network blocks VPN traffic, the server is busy, or the configuration was deleted in your Proton account. Try another server, or another port in Settings.
- **No internet after a crash**: start PortableVPN again, or run `PortableVPN.exe -reset-proxy`, or switch off *Use a proxy server* in Windows Settings → Network & Internet → Proxy.
- **Log**: dashboard → Log, or `data\portablevpn.log` (private keys are never written to it).

### Privacy and security

- The private keys in your `.conf` files never leave your computer and are never logged. Don't commit them (`.gitignore` blocks `*.conf`).
- The dashboard listens on `127.0.0.1` only, needs a random key in its URL and a per-session token for every action; other websites cannot control it.
- After connecting, the public IP is looked up through the VPN at `www.cloudflare.com/cdn-cgi/trace`.

### Building from source

Requirements: Go 1.24 or newer. No cgo, no C compiler.

```sh
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w -H windowsgui" -o PortableVPN.exe .
scripts/build.sh 1.2.0        # all Windows zips (with the extension) + Linux binary into dist/
scripts/build-extension.sh    # only the browser extension (Chrome folder/zip, Firefox .xpi)
scripts/build-vscode.sh       # only the VS Code / Antigravity extension (.vsix with engines for all platforms)
go test ./...                 # unit and end-to-end tests (a WireGuard server runs inside the tests)
go build -o vscode-extension/bin/linux-x64/portablevpn-engine ./cmd/portablevpn-engine && node vscode-extension/test/run.js
                              # editor extension end-to-end test (real engine, fake editor API)
```

Optional — give the exe its icon, version information and manifest (`winres/winres.json`):

```sh
go run github.com/tc-hib/go-winres@v0.3.3 make --in winres/winres.json --out rsrc --arch amd64,386,arm64
```

This writes `rsrc_windows_*.syso`, which `go build` then picks up automatically.

Trying it without a VPN account:

```sh
go run ./tools/testserver -out TEST-1.conf    # local user-space WireGuard server
go run . -data ./data -configs ./configs      # import TEST-1.conf, connect, then open http://test.example/ through the proxy
```

### Project layout

| Path | Contents |
|---|---|
| `main.go`, `platform_windows.go` | start-up, portable folders, tray icon, dashboard window |
| `internal/wgconf` | `.conf` parser, Proton server names |
| `internal/tunnel` | user-space WireGuard + gVisor network stack, DNS cache, port fallback |
| `internal/proxy` | HTTP / SOCKS5 / SOCKS4a proxy |
| `internal/sysproxy` | Windows proxy switch (WinINET) with crash recovery |
| `internal/core` | connection manager, settings, logs |
| `internal/web` | dashboard (embedded HTML/CSS/JS) and its API |
| `extension/` | browser extension (Chrome/Edge service worker, Firefox event page) |
| `cmd/portablevpn-engine` | headless engine for the editor extension (shared by all windows, JSON-lines control on 127.0.0.1) |
| `vscode-extension/` | VS Code / Antigravity extension |
| `tools/` | icon generator, test server |

### Credits

Built on [wireguard-go](https://git.zx2c4.com/wireguard-go) (MIT), [gVisor](https://gvisor.dev) (Apache-2.0) and [fyne.io/systray](https://github.com/fyne-io/systray) (Apache-2.0). Full license texts are in `THIRD_PARTY_NOTICES.txt` inside each release zip. "WireGuard" is a registered trademark of Jason A. Donenfeld. PortableVPN is not affiliated with Proton AG.
