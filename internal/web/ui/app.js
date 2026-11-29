'use strict';
(() => {
  const TOKEN = document.querySelector('meta[name="pvpn-token"]').content;
  const $ = (id) => document.getElementById(id);

  const I18N = {
    en: {
      tagline: 'WireGuard VPN · no installation, no admin rights',
      state_disconnected: 'Disconnected',
      state_connecting: 'Connecting…',
      state_reconnecting: 'Reconnecting…',
      state_connected: 'Connected',
      state_unhealthy: 'No answer from the server',
      chip_disconnected: 'Off',
      chip_connecting: 'Connecting',
      chip_connected: 'Protected',
      chip_unhealthy: 'No answer',
      sub_pick: 'Choose a server, then press the button.',
      sub_no_servers: 'Import a WireGuard .conf file to get started.',
      sub_ready: 'Ready to connect to {name}.',
      sub_connecting: 'Connecting to {name}…',
      sub_connected: 'Your browsers now go through {name}.',
      sub_connected_manual: 'Programs that use the proxy below now go through {name}.',
      sub_unhealthy: '{name} stopped answering. Waiting for it…',
      btn_connect: 'Connect',
      btn_disconnect: 'Disconnect',
      btn_cancel: 'Cancel',
      stat_download: 'Download',
      stat_upload: 'Upload',
      stat_time: 'Connected for',
      stat_ip: 'Public IP',
      total: 'total {v}',
      last_hs: 'handshake {v} ago',
      ip_checking: 'checking…',
      ip_failed: 'unknown',
      ip_recheck: 'Check again',
      proxy_title: 'Local proxy',
      proxy_desc: 'Works as HTTP, HTTPS and SOCKS5 proxy. Programs with their own proxy settings (Telegram, Firefox, download managers…) can use this address.',
      copy: 'Copy',
      copied: 'Copied to the clipboard',
      sysproxy_label: 'Use as Windows proxy (browsers use the VPN automatically)',
      sysproxy_on: 'The Windows proxy is on. It is put back automatically when you disconnect or exit.',
      sysproxy_will: 'The Windows proxy will be switched on when you connect.',
      sysproxy_off: 'Only programs you set up manually will use the VPN.',
      sysproxy_unsupported: 'Not available on this system: set the proxy in your programs.',
      active_conns: '{n} active connection(s)',
      servers_title: 'Servers',
      import: 'Import .conf',
      open_folder: 'Open folder',
      folder_at: 'Configuration folder: {p}',
      search: 'Search servers…',
      free: 'Free',
      via: 'via {c}',
      delete: 'Delete',
      connect: 'Connect',
      connected_tag: 'Connected',
      confirm_delete: 'Delete "{name}"? The file is removed from the configuration folder.',
      not_supported_ovpn: 'OpenVPN file: needs administrator rights. Download the WireGuard version instead.',
      invalid_file: 'Invalid file: {e}',
      too_big: 'file is too large',
      empty_title: 'No servers yet',
      step1: 'Sign in at account.protonvpn.com and open Downloads → WireGuard configuration.',
      step2: 'Give the key a name, pick a server and press Create, then Download.',
      step3: 'Drag the .conf files onto this window, or press "Import .conf".',
      only_wireguard: 'Only WireGuard (.conf) files work without administrator rights.',
      drop_here: 'Drop .conf files here to import them',
      imported: 'Imported {n} file(s)',
      err_no_handshake: 'The server did not answer. Your network may block VPN (UDP) traffic, the server may be busy, or this configuration was deleted from your Proton account. Try another server, or another port in Settings.',
      err_resolve: 'The server address could not be found. Check your internet connection.',
      err_openvpn: 'OpenVPN files need administrator rights. Use a WireGuard (.conf) file.',
      err_other: 'The connection failed.',
      details: 'Details',
      settings_title: 'Settings',
      s_language: 'Language',
      s_lang_auto: 'Automatic',
      s_port_mode: 'Server port',
      s_port_auto: 'Automatic (try other ports if blocked)',
      s_port_file: 'Only the port in the file',
      s_proxy_port: 'Local proxy port',
      s_mtu: 'MTU (0 = automatic)',
      s_keepalive: 'Keepalive (seconds)',
      s_auto_connect: 'Connect automatically when PortableVPN starts',
      s_auto_reconnect: 'Reconnect automatically when the server stops answering',
      s_app_window: 'Open this dashboard in its own window',
      s_debug: 'Detailed log (for troubleshooting)',
      save: 'Save',
      saved: 'Settings saved',
      help_title: 'Help',
      logs_title: 'Log',
      copy_log: 'Copy log',
      open_data_folder: 'Open data folder',
      quit: 'Exit PortableVPN',
      confirm_quit: 'Disconnect and exit PortableVPN?',
      quit_done: 'PortableVPN has exited. You can close this window.',
      offline: 'PortableVPN is not running. Start PortableVPN.exe again.',
      tray_hint: 'Tip: PortableVPN keeps running in the notification area (next to the clock) when you close this window. Right-click its icon to exit.',
      dismiss: 'OK',
      data_folder: 'data',
      sec: '{n}s',
      min: '{n} min',
      hour: '{n} h',
      ext_title: 'Browser extension',
      ext_desc: 'The PortableVPN extension for Chrome, Edge and Firefox sends only that browser through the VPN, blocks WebRTC leaks and lets you connect from the toolbar. It works together with this program.',
      ext_step1: 'Install it from the "extensions" folder next to PortableVPN.exe (steps in extensions\\README.txt).',
      ext_step2: 'Click its toolbar icon and paste the pairing code below.',
      ext_step3: 'Keep the code private: it lets the extension control PortableVPN.',
      ext_show: 'Show pairing code',
      ext_reset: 'Create a new code (unpairs the extension)',
      ext_confirm_reset: 'Create a new pairing code? The extension will need the new code.',
    },
    ar: {
      tagline: 'VPN عبر WireGuard · بدون تثبيت أو صلاحيات مسؤول',
      state_disconnected: 'غير متصل',
      state_connecting: 'جارٍ الاتصال…',
      state_reconnecting: 'جارٍ إعادة الاتصال…',
      state_connected: 'متصل',
      state_unhealthy: 'لا يوجد رد من الخادم',
      chip_disconnected: 'متوقف',
      chip_connecting: 'جارٍ الاتصال',
      chip_connected: 'محمي',
      chip_unhealthy: 'لا يوجد رد',
      sub_pick: 'اختر خادمًا ثم اضغط الزر.',
      sub_no_servers: 'استورد ملف WireGuard بصيغة ‎.conf للبدء.',
      sub_ready: 'جاهز للاتصال بـ {name}.',
      sub_connecting: 'جارٍ الاتصال بـ {name}…',
      sub_connected: 'المتصفحات تمر الآن عبر {name}.',
      sub_connected_manual: 'البرامج التي تستخدم البروكسي أدناه تمر الآن عبر {name}.',
      sub_unhealthy: 'توقف {name} عن الرد. جارٍ انتظاره…',
      btn_connect: 'اتصال',
      btn_disconnect: 'قطع الاتصال',
      btn_cancel: 'إلغاء',
      stat_download: 'التنزيل',
      stat_upload: 'الرفع',
      stat_time: 'مدة الاتصال',
      stat_ip: 'عنوان IP العام',
      total: 'الإجمالي {v}',
      last_hs: 'آخر مصافحة قبل {v}',
      ip_checking: 'جارٍ الفحص…',
      ip_failed: 'غير معروف',
      ip_recheck: 'إعادة الفحص',
      proxy_title: 'البروكسي المحلي',
      proxy_desc: 'يعمل كبروكسي HTTP و HTTPS و SOCKS5. البرامج التي لها إعدادات بروكسي خاصة بها (تيليجرام، فايرفوكس، برامج التحميل…) يمكنها استخدام هذا العنوان.',
      copy: 'نسخ',
      copied: 'تم النسخ',
      sysproxy_label: 'استخدامه كبروكسي لويندوز (المتصفحات تستخدم الـ VPN تلقائيًا)',
      sysproxy_on: 'بروكسي ويندوز مفعّل، وسيعود إلى وضعه السابق تلقائيًا عند قطع الاتصال أو الخروج.',
      sysproxy_will: 'سيُفعَّل بروكسي ويندوز عند الاتصال.',
      sysproxy_off: 'فقط البرامج التي تضبطها يدويًا ستستخدم الـ VPN.',
      sysproxy_unsupported: 'غير متاح على هذا النظام: اضبط البروكسي داخل برامجك.',
      active_conns: 'عدد الاتصالات النشطة: {n}',
      servers_title: 'الخوادم',
      import: 'استيراد ‎.conf',
      open_folder: 'فتح المجلد',
      folder_at: 'مجلد الإعدادات: {p}',
      search: 'ابحث عن خادم…',
      free: 'مجاني',
      via: 'عبر {c}',
      delete: 'حذف',
      connect: 'اتصال',
      connected_tag: 'متصل',
      confirm_delete: 'حذف «{name}»؟ سيُحذف الملف من مجلد الإعدادات.',
      not_supported_ovpn: 'ملف OpenVPN: يحتاج صلاحيات المسؤول. نزّل نسخة WireGuard بدلًا منه.',
      invalid_file: 'ملف غير صالح: {e}',
      too_big: 'الملف كبير جدًا',
      empty_title: 'لا توجد خوادم بعد',
      step1: 'سجّل الدخول إلى account.protonvpn.com وافتح Downloads ثم WireGuard configuration.',
      step2: 'اكتب اسمًا للمفتاح، واختر خادمًا، واضغط Create ثم Download.',
      step3: 'اسحب ملفات ‎.conf إلى هذه النافذة، أو اضغط «استيراد ‎.conf».',
      only_wireguard: 'تعمل ملفات WireGuard ‏(.conf) فقط بدون صلاحيات المسؤول.',
      drop_here: 'أفلت ملفات ‎.conf هنا لاستيرادها',
      imported: 'تم استيراد {n} ملف',
      err_no_handshake: 'لم يرد الخادم. قد تكون شبكتك تحجب حركة الـ VPN ‏(UDP)، أو الخادم مشغول، أو أن هذا الملف حُذف من حسابك في Proton. جرّب خادمًا آخر أو منفذًا آخر من الإعدادات.',
      err_resolve: 'تعذّر العثور على عنوان الخادم. تحقّق من اتصالك بالإنترنت.',
      err_openvpn: 'ملفات OpenVPN تحتاج صلاحيات المسؤول. استخدم ملف WireGuard ‏(.conf).',
      err_other: 'فشل الاتصال.',
      details: 'التفاصيل',
      settings_title: 'الإعدادات',
      s_language: 'اللغة',
      s_lang_auto: 'تلقائي',
      s_port_mode: 'منفذ الخادم',
      s_port_auto: 'تلقائي (تجربة منافذ أخرى عند الحجب)',
      s_port_file: 'المنفذ الموجود في الملف فقط',
      s_proxy_port: 'منفذ البروكسي المحلي',
      s_mtu: 'MTU ‏(0 = تلقائي)',
      s_keepalive: 'إبقاء الاتصال (بالثواني)',
      s_auto_connect: 'الاتصال تلقائيًا عند تشغيل PortableVPN',
      s_auto_reconnect: 'إعادة الاتصال تلقائيًا إذا توقف الخادم عن الرد',
      s_app_window: 'فتح لوحة التحكم في نافذة مستقلة',
      s_debug: 'سجل مفصّل (لتشخيص المشاكل)',
      save: 'حفظ',
      saved: 'تم حفظ الإعدادات',
      help_title: 'مساعدة',
      logs_title: 'السجل',
      copy_log: 'نسخ السجل',
      open_data_folder: 'فتح مجلد البيانات',
      quit: 'إغلاق PortableVPN',
      confirm_quit: 'قطع الاتصال وإغلاق PortableVPN؟',
      quit_done: 'تم إغلاق PortableVPN. يمكنك إغلاق هذه النافذة.',
      offline: 'برنامج PortableVPN لا يعمل. شغّل PortableVPN.exe مرة أخرى.',
      tray_hint: 'تلميح: يبقى PortableVPN يعمل في منطقة الإشعارات (بجانب الساعة) عند إغلاق هذه النافذة. انقر بالزر الأيمن على أيقونته للخروج.',
      dismiss: 'حسنًا',
      data_folder: 'البيانات',
      sec: '{n} ث',
      min: '{n} د',
      hour: '{n} س',
      ext_title: 'إضافة المتصفح',
      ext_desc: 'إضافة PortableVPN لمتصفحات Chrome وEdge وFirefox تمرّر هذا المتصفح فقط عبر الـ VPN، وتمنع تسريب WebRTC، وتتيح لك الاتصال من شريط الأدوات. تعمل مع هذا البرنامج ولا تغني عنه.',
      ext_step1: 'ثبّتها من مجلد «extensions» بجانب PortableVPN.exe (الخطوات في extensions\\README.txt).',
      ext_step2: 'اضغط أيقونتها في شريط الأدوات والصق رمز الربط أدناه.',
      ext_step3: 'لا تشارك هذا الرمز: فهو يسمح للإضافة بالتحكم في PortableVPN.',
      ext_show: 'إظهار رمز الربط',
      ext_reset: 'إنشاء رمز جديد (يفصل الإضافة)',
      ext_confirm_reset: 'إنشاء رمز ربط جديد؟ ستحتاج الإضافة إلى الرمز الجديد.',
    },
  };

  const HELP = {
    en: [
      ['How does it work without admin rights?', [
        'Normal VPN apps install a virtual network adapter, which needs administrator rights. PortableVPN runs the WireGuard protocol inside the program instead and offers the tunnel as a local proxy on 127.0.0.1. Only the proxy setting of your own Windows account is changed: no installation, no driver, no admin.',
      ]],
      ['Which programs use the VPN?', [
        'With "Use as Windows proxy" on: Edge, Chrome, Firefox (default settings) and most programs that follow the Windows proxy.',
        'Other programs (Telegram, download managers, some games) need the proxy address entered in their own settings; choose SOCKS5 when you can.',
        'Programs that ignore proxy settings do not go through the VPN.',
      ]],
      ['Where do I get configuration files?', [
        'account.protonvpn.com → Downloads → WireGuard configuration. Each file contains a private key: keep it to yourself.',
        'OpenVPN (.ovpn) files cannot work without a driver, so they need administrator rights.',
      ]],
      ['It does not connect', [
        'Try another server.',
        'Keep "Server port" on Automatic: when port 51820 is blocked, PortableVPN also tries 443, 88, 1224, 500 and 4500.',
        'Some networks (schools, offices) block every VPN; nothing can be done in that case.',
        'If Windows Firewall shows a message you may press Cancel: the VPN still works.',
      ]],
      ['The internet stopped working after a crash', [
        'Start PortableVPN again: it puts your previous proxy setting back by itself.',
        'Or open Windows Settings → Network & Internet → Proxy and switch off "Use a proxy server".',
      ]],
    ],
    ar: [
      ['كيف يعمل بدون صلاحيات المسؤول؟', [
        'تطبيقات الـ VPN العادية تثبّت كرت شبكة افتراضيًا، وهذا يحتاج صلاحيات المسؤول. أما PortableVPN فيشغّل بروتوكول WireGuard داخل البرنامج نفسه ويقدّم النفق كبروكسي محلي على 127.0.0.1، ولا يغيّر إلا إعداد البروكسي الخاص بحسابك في ويندوز: بدون تثبيت أو تعريفات أو صلاحيات مسؤول.',
      ]],
      ['ما البرامج التي تستخدم الـ VPN؟', [
        'عند تفعيل «استخدامه كبروكسي لويندوز»: متصفحات Edge وChrome وFirefox (بإعداداته الافتراضية) ومعظم البرامج التي تتبع بروكسي ويندوز.',
        'البرامج الأخرى (تيليجرام، برامج التحميل، بعض الألعاب) تحتاج إلى إدخال عنوان البروكسي في إعداداتها؛ اختر SOCKS5 إن أمكن.',
        'البرامج التي تتجاهل إعدادات البروكسي لا تمر عبر الـ VPN.',
      ]],
      ['من أين أحصل على ملفات الإعداد؟', [
        'من account.protonvpn.com ثم Downloads ثم WireGuard configuration. كل ملف يحتوي على مفتاح خاص: لا تشاركه مع أحد.',
        'ملفات OpenVPN ‏(.ovpn) لا تعمل بدون تعريف شبكة، لذلك تحتاج صلاحيات المسؤول.',
      ]],
      ['لا يتصل', [
        'جرّب خادمًا آخر.',
        'اترك «منفذ الخادم» على تلقائي: عند حجب المنفذ 51820 يجرّب البرنامج المنافذ 443 و88 و1224 و500 و4500.',
        'بعض الشبكات (المدارس والشركات) تحجب كل أنواع الـ VPN، وعندها لا يوجد حل.',
        'إذا ظهرت رسالة من جدار حماية ويندوز يمكنك الضغط على «إلغاء»؛ الـ VPN يبقى يعمل.',
      ]],
      ['توقف الإنترنت بعد إغلاق مفاجئ', [
        'شغّل PortableVPN مرة أخرى وسيُعيد إعداد البروكسي السابق تلقائيًا.',
        'أو افتح إعدادات ويندوز ← الشبكة والإنترنت ← الوكيل (Proxy) وأوقف «استخدام خادم وكيل».',
      ]],
    ],
  };

  let lang = pickLang();
  let status = null;
  let servers = [];
  let settings = null;
  let selectedId = null;
  let logSeq = 0;
  let offline = false;
  let stopped = false;
  let lastActiveId = null;

  function storageGet(k) { try { return localStorage.getItem(k); } catch (e) { return null; } }
  function storageSet(k, v) { try { localStorage.setItem(k, v); } catch (e) { /* ignore */ } }

  function pickLang() {
    const set = document.documentElement.dataset.langSetting;
    if (set === 'ar' || set === 'en') return set;
    const saved = storageGet('pvpn-lang');
    if (saved === 'ar' || saved === 'en') return saved;
    return (navigator.language || '').toLowerCase().startsWith('ar') ? 'ar' : 'en';
  }

  // iso() isolates a value (server name, number with unit, path) so that it
  // keeps its own direction inside Arabic text: "NL-FREE#1", "12 KB/s".
  const iso = (v) => '\u2068' + String(v) + '\u2069';
  // Names such as NL-FREE#1 must not be split at the hyphen.
  const isoName = (v) => iso(String(v).replace(/-/g, '\u2011'));

  function t(key, vars) {
    let s = (I18N[lang] && I18N[lang][key]) || I18N.en[key] || key;
    if (vars) for (const k of Object.keys(vars)) s = s.split('{' + k + '}').join(iso(vars[k]));
    return s;
  }

  const regionNames = {};
  function countryName(cc) {
    if (!cc) return '';
    try {
      if (!regionNames[lang]) regionNames[lang] = new Intl.DisplayNames([lang], { type: 'region' });
      return regionNames[lang].of(cc) || cc;
    } catch (e) { return cc; }
  }

  function el(tag, cls, text) {
    const e = document.createElement(tag);
    if (cls) e.className = cls;
    if (text !== undefined) e.textContent = text;
    return e;
  }

  const ICON_TRASH = '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M3 6h18"/><path d="M8 6V4h8v2"/><path d="M19 6l-1 14H6L5 6"/><path d="M10 11v6M14 11v6"/></svg>';

  async function api(method, path, body) {
    const opts = { method, headers: { 'X-PVPN-Token': TOKEN } };
    if (body !== undefined) {
      opts.headers['Content-Type'] = 'application/json';
      opts.body = JSON.stringify(body);
    }
    let res;
    try {
      res = await fetch(path, opts);
    } catch (e) {
      setOffline(true);
      throw e;
    }
    setOffline(false);
    let data = null;
    try { data = await res.json(); } catch (e) { /* no body */ }
    if (!res.ok) {
      if (res.status === 403 && data && data.code === 'bad_token') {
        location.reload(); // PortableVPN was restarted: get the new token
      }
      const err = new Error((data && data.error) || res.statusText);
      err.code = data && data.code;
      throw err;
    }
    return data;
  }

  function setOffline(v) {
    if (offline === v) return;
    offline = v;
    $('offlineBanner').hidden = !v || stopped;
  }

  let toastTimer = 0;
  function toast(msg, bad) {
    const tEl = $('toast');
    tEl.textContent = msg;
    tEl.classList.toggle('bad', !!bad);
    tEl.hidden = false;
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => { tEl.hidden = true; }, bad ? 7000 : 2500);
  }

  // ---------- formatting ----------
  function fmtBytes(n) {
    const units = ['B', 'KB', 'MB', 'GB', 'TB'];
    let i = 0;
    n = Number(n) || 0;
    while (n >= 1024 && i < units.length - 1) { n /= 1024; i++; }
    return (i === 0 ? Math.round(n) : n.toFixed(n < 10 ? 1 : 0)) + ' ' + units[i];
  }
  function fmtRate(n) { return fmtBytes(n) + '/s'; }
  function pad(n) { return String(n).padStart(2, '0'); }
  function fmtClock(sec) {
    sec = Math.max(0, Math.floor(sec));
    const h = Math.floor(sec / 3600), m = Math.floor((sec % 3600) / 60), s = sec % 60;
    return h ? h + ':' + pad(m) + ':' + pad(s) : m + ':' + pad(s);
  }
  function fmtShort(sec) {
    sec = Math.max(0, Math.round(sec));
    if (sec < 90) return t('sec', { n: sec });
    if (sec < 5400) return t('min', { n: Math.round(sec / 60) });
    return t('hour', { n: Math.round(sec / 3600) });
  }

  // ---------- rendering ----------
  function viewState() {
    if (!status) return 'disconnected';
    if (status.state === 'connected') return status.healthy ? 'connected' : 'unhealthy';
    if (status.state === 'connecting') return 'connecting';
    return 'disconnected';
  }

  function selectedServer() {
    return servers.find((s) => s.id === selectedId && s.kind === 'wireguard');
  }

  function render() {
    if (!status) return;
    const vs = viewState();
    const name = isoName((status.server && status.server.name) || '');
    $('hero').dataset.state = vs;
    const chip = $('stateChip');
    chip.dataset.state = vs;
    chip.textContent = t('chip_' + vs);

    let title, sub, label;
    switch (vs) {
      case 'connected':
        title = t('state_connected');
        sub = status.system_proxy_active ? t('sub_connected', { name }) : t('sub_connected_manual', { name });
        label = t('btn_disconnect');
        break;
      case 'unhealthy':
        title = t('state_unhealthy');
        sub = t('sub_unhealthy', { name });
        label = t('btn_disconnect');
        break;
      case 'connecting':
        title = status.reconnecting ? t('state_reconnecting') : t('state_connecting');
        sub = t('sub_connecting', { name });
        label = t('btn_cancel');
        break;
      default: {
        title = t('state_disconnected');
        const sel = selectedServer();
        if (!servers.some((s) => s.kind === 'wireguard')) sub = t('sub_no_servers');
        else if (sel) sub = t('sub_ready', { name: isoName(sel.name) });
        else sub = t('sub_pick');
        label = t('btn_connect');
      }
    }
    $('stateText').textContent = title;
    $('stateSub').textContent = sub;
    $('powerLabel').textContent = label;
    $('powerBtn').setAttribute('aria-label', label);
    document.title = (vs === 'connected' ? '● ' : '') + 'PortableVPN';

    const showErr = !!status.error_code;
    $('errorBox').hidden = !showErr;
    if (showErr) {
      const key = 'err_' + status.error_code;
      $('errorText').textContent = I18N.en[key] ? t(key) : t('err_other');
      $('errorDetail').textContent = status.error || '';
    }

    const live = status.state === 'connected';
    $('stats').hidden = !live;
    if (live) {
      $('rxRate').textContent = iso(fmtRate(status.rx_rate));
      $('txRate').textContent = iso(fmtRate(status.tx_rate));
      $('rxTotal').textContent = t('total', { v: fmtBytes(status.rx_bytes) });
      $('txTotal').textContent = t('total', { v: fmtBytes(status.tx_bytes) });
      const since = status.connected_at ? (Date.now() - Date.parse(status.connected_at)) / 1000 : 0;
      $('uptime').textContent = fmtClock(since);
      const hs = status.last_handshake ? (Date.now() - Date.parse(status.last_handshake)) / 1000 : null;
      $('handshake').textContent = hs === null ? '' : t('last_hs', { v: fmtShort(hs) });
      let ip;
      if (status.ip_state === 'done' && status.ip && status.ip.ip) {
        ip = iso(status.ip.ip) + (status.ip.country ? ' · ' + countryName(status.ip.country) : '');
      } else if (status.ip_state === 'failed') ip = t('ip_failed');
      else ip = t('ip_checking');
      $('publicIP').textContent = ip;
      $('publicIP').title = ip;
    }

    $('proxyAddr').textContent = status.proxy_addr || '—';
    if (status.proxy_error) $('proxyAddr').textContent = status.proxy_error;

    const supported = status.system_proxy_supported;
    const toggle = $('sysProxyToggle');
    toggle.disabled = !supported;
    $('sysProxyRow').classList.toggle('disabled', !supported);
    if (settings && document.activeElement !== toggle) toggle.checked = supported && settings.system_proxy;
    let note;
    if (!supported) note = t('sysproxy_unsupported');
    else if (status.system_proxy_active) note = t('sysproxy_on');
    else if (settings && settings.system_proxy) note = t('sysproxy_will');
    else note = t('sysproxy_off');
    if (status.system_proxy_error) note += ' ⚠ ' + status.system_proxy_error;
    $('sysProxyNote').textContent = note;
    $('activeConns').textContent = live ? t('active_conns', { n: status.active_conns }) : '';

    $('versionText').textContent = 'PortableVPN ' + status.version + ' · ' + t('data_folder') + ': ' + iso(status.data_dir);

    const activeId = status.state !== 'disconnected' && status.server ? status.server.id : null;
    if (activeId !== lastActiveId) {
      lastActiveId = activeId;
      if (activeId) selectedId = activeId;
      renderServers();
    }
  }

  function renderServers() {
    const list = $('serverList');
    const q = $('search').value.trim().toLowerCase();
    const activeId = status && status.state !== 'disconnected' && status.server ? status.server.id : null;
    if (!selectedId || !servers.some((s) => s.id === selectedId)) {
      const last = settings && settings.last_server;
      const firstGood = servers.find((s) => s.kind === 'wireguard');
      selectedId = activeId || (servers.some((s) => s.id === last) ? last : (firstGood && firstGood.id)) || null;
    }
    $('emptyState').hidden = servers.length > 0;
    $('search').hidden = servers.length < 6;
    list.textContent = '';
    for (const s of servers) {
      const hay = [s.name, s.id, s.country, countryName(s.country), s.city, s.endpoint].join(' ').toLowerCase();
      if (q && !hay.includes(q)) continue;
      const good = s.kind === 'wireguard';
      const li = el('li', 'server');
      if (!good) li.classList.add('bad');
      if (s.id === selectedId) li.classList.add('selected');
      if (s.id === activeId) li.classList.add('active');
      li.append(el('span', 'cc', s.country || '—'));
      const info = el('div', 'server-info');
      const nameEl = el('div', 'server-name');
      nameEl.append(el('bdi', '', s.name || s.id));
      if (s.free) nameEl.append(el('span', 'tag free', t('free')));
      if (s.secure_core) nameEl.append(el('span', 'tag sc', 'Secure Core'));
      if (s.tor) nameEl.append(el('span', 'tag', 'Tor'));
      info.append(nameEl);
      if (good) {
        const parts = [];
        if (s.country) parts.push(countryName(s.country) + (s.city ? ' (' + s.city + ')' : ''));
        if (s.secure_core && s.entry_country) parts.push(t('via', { c: countryName(s.entry_country) }));
        const meta = el('div', 'server-meta');
        meta.append(document.createTextNode(parts.join(' · ') + (parts.length ? ' · ' : '')));
        meta.append(el('bdi', 'ltr', s.endpoint || ''));
        info.append(meta);
      } else {
        info.append(el('div', 'server-error', s.kind === 'openvpn' ? t('not_supported_ovpn') : t('invalid_file', { e: s.error || '' })));
      }
      li.append(info);
      if (good) {
        if (s.id === activeId) {
          li.append(el('span', 'tag free', t('connected_tag')));
        } else {
          const b = el('button', 'ghost small', t('connect'));
          b.type = 'button';
          b.addEventListener('click', (ev) => { ev.stopPropagation(); connect(s.id); });
          li.append(b);
        }
      }
      const del = el('button', 'icon-btn');
      del.type = 'button';
      del.title = t('delete');
      del.setAttribute('aria-label', t('delete') + ' ' + (s.name || s.id));
      del.innerHTML = ICON_TRASH;
      del.addEventListener('click', (ev) => { ev.stopPropagation(); removeServer(s); });
      li.append(del);
      if (good) {
        li.addEventListener('click', () => { selectedId = s.id; renderServers(); render(); });
        li.addEventListener('dblclick', () => connect(s.id));
      }
      list.append(li);
    }
  }

  function renderHelp() {
    const body = $('helpBody');
    body.textContent = '';
    for (const [title, paras] of HELP[lang] || HELP.en) {
      body.append(el('h3', '', title));
      if (paras.length === 1) body.append(el('p', '', paras[0]));
      else {
        const ul = el('ul');
        for (const p of paras) ul.append(el('li', '', p));
        body.append(ul);
      }
    }
    const p = el('p');
    const a = el('a', '', 'account.protonvpn.com/downloads');
    a.href = 'https://account.protonvpn.com/downloads';
    a.target = '_blank';
    a.rel = 'noopener noreferrer';
    a.classList.add('ltr');
    p.append(a);
    body.append(p);
  }

  function applyLang() {
    document.documentElement.lang = lang;
    document.documentElement.dir = lang === 'ar' ? 'rtl' : 'ltr';
    document.querySelectorAll('[data-i18n]').forEach((e) => { e.textContent = t(e.dataset.i18n); });
    $('search').placeholder = t('search');
    $('langBtn').textContent = lang === 'ar' ? 'English' : 'العربية';
    renderHelp();
    render();
    renderServers();
  }

  function fillSettingsForm() {
    if (!settings) return;
    const f = $('settingsForm');
    f.language.value = settings.language || '';
    f.port_mode.value = settings.port_mode || 'auto';
    if (f.port_mode.value !== (settings.port_mode || 'auto')) {
      const o = el('option', '', settings.port_mode);
      o.value = settings.port_mode;
      f.port_mode.append(o);
      f.port_mode.value = settings.port_mode;
    }
    f.proxy_port.value = settings.proxy_port;
    f.mtu.value = settings.mtu || 0;
    f.keepalive.value = settings.keepalive;
    f.auto_connect.checked = !!settings.auto_connect;
    f.auto_reconnect.checked = !!settings.auto_reconnect;
    f.app_window.checked = !!settings.app_window;
    f.debug.checked = !!settings.debug;
  }

  // ---------- actions ----------
  async function refreshStatus() {
    try {
      status = await api('GET', '/api/status');
      render();
    } catch (e) { /* offline banner handles it */ }
  }

  async function refreshServers() {
    try {
      servers = await api('GET', '/api/servers');
      renderServers();
      render();
    } catch (e) { /* ignore */ }
  }

  async function refreshSettings() {
    try {
      settings = await api('GET', '/api/settings');
      fillSettingsForm();
      render();
    } catch (e) { /* ignore */ }
  }

  async function connect(id) {
    if (id) selectedId = id;
    try {
      status = await api('POST', '/api/connect', { id: id || selectedId || '' });
      render();
      renderServers();
    } catch (e) { toast(e.message, true); }
  }

  async function disconnect() {
    try {
      status = await api('POST', '/api/disconnect');
      render();
      renderServers();
    } catch (e) { toast(e.message, true); }
  }

  async function removeServer(s) {
    if (!confirm(t('confirm_delete', { name: s.name || s.id }))) return;
    try {
      await api('DELETE', '/api/servers/' + encodeURIComponent(s.id));
      if (selectedId === s.id) selectedId = null;
      await refreshServers();
      refreshStatus();
    } catch (e) { toast(e.message, true); }
  }

  async function importFiles(files) {
    let ok = 0;
    const errors = [];
    for (const f of files) {
      if (f.size > 65536) { errors.push(f.name + ': ' + t('too_big')); continue; }
      try {
        const text = await f.text();
        const entry = await api('POST', '/api/servers', { name: f.name, content: text });
        ok++;
        selectedId = entry.id;
      } catch (e) {
        errors.push(f.name + ': ' + (e.code === 'openvpn' ? t('not_supported_ovpn') : e.message));
      }
    }
    await refreshServers();
    if (errors.length) toast(errors.join('\n'), true);
    else if (ok) toast(t('imported', { n: ok }));
  }

  async function saveSettings(patch, quiet) {
    try {
      settings = await api('PUT', '/api/settings', patch);
      fillSettingsForm();
      if (!quiet) toast(t('saved'));
      await refreshStatus();
      return true;
    } catch (e) {
      toast(e.message, true);
      return false;
    }
  }

  async function copyText(text) {
    try {
      await navigator.clipboard.writeText(text);
    } catch (e) {
      const ta = el('textarea');
      ta.value = text;
      document.body.append(ta);
      ta.select();
      try { document.execCommand('copy'); } catch (e2) { /* ignore */ }
      ta.remove();
    }
    toast(t('copied'));
  }

  async function pollLogs() {
    if (!$('logsCard').open) return;
    try {
      const lines = await api('GET', '/api/logs?since=' + logSeq);
      if (!lines.length) return;
      const view = $('logView');
      const atBottom = view.scrollTop + view.clientHeight >= view.scrollHeight - 20;
      for (const ln of lines) {
        logSeq = Math.max(logSeq, ln.seq);
        const d = new Date(ln.time);
        const row = el('div', ln.level, pad(d.getHours()) + ':' + pad(d.getMinutes()) + ':' + pad(d.getSeconds()) + '  ' + ln.text);
        view.append(row);
      }
      while (view.childNodes.length > 1500) view.firstChild.remove();
      if (atBottom) view.scrollTop = view.scrollHeight;
    } catch (e) { /* ignore */ }
  }

  // ---------- wiring ----------
  $('powerBtn').addEventListener('click', () => {
    if (viewState() === 'disconnected') connect(selectedId);
    else disconnect();
  });
  $('langBtn').addEventListener('click', () => {
    lang = lang === 'ar' ? 'en' : 'ar';
    storageSet('pvpn-lang', lang);
    applyLang();
    saveSettings({ language: lang }, true);
  });
  $('ipRecheck').addEventListener('click', () => {
    api('POST', '/api/check-ip').then(refreshStatus).catch((e) => toast(e.message, true));
  });
  $('copyProxy').addEventListener('click', () => { if (status && status.proxy_addr) copyText(status.proxy_addr); });
  $('sysProxyToggle').addEventListener('change', (e) => { saveSettings({ system_proxy: e.target.checked }, true); });
  $('importBtn').addEventListener('click', () => $('fileInput').click());
  $('fileInput').addEventListener('change', (e) => {
    const files = Array.from(e.target.files || []);
    e.target.value = '';
    if (files.length) importFiles(files);
  });
  const openFolder = (which) => api('POST', '/api/open-folder', { which })
    .catch(() => toast(t('folder_at', { p: which === 'data' ? status.data_dir : status.config_dir })));
  $('folderBtn').addEventListener('click', () => openFolder('configs'));
  $('dataFolderBtn').addEventListener('click', () => openFolder('data'));
  $('search').addEventListener('input', renderServers);
  $('settingsForm').addEventListener('submit', async (e) => {
    e.preventDefault();
    const f = e.target;
    const patch = {
      language: f.language.value,
      port_mode: f.port_mode.value,
      proxy_port: Number(f.proxy_port.value),
      mtu: Number(f.mtu.value) || 0,
      keepalive: Number(f.keepalive.value),
      auto_connect: f.auto_connect.checked,
      auto_reconnect: f.auto_reconnect.checked,
      app_window: f.app_window.checked,
      debug: f.debug.checked,
    };
    if (await saveSettings(patch)) {
      if (patch.language && patch.language !== lang) { lang = patch.language; storageSet('pvpn-lang', lang); applyLang(); }
    }
  });
  $('logsCard').addEventListener('toggle', pollLogs);
  const showPairing = (code) => {
    $('extCode').textContent = code;
    $('extCopy').hidden = false;
    $('extShow').hidden = true;
  };
  $('extShow').addEventListener('click', () => {
    api('GET', '/api/extension').then((r) => showPairing(r.code)).catch((e) => toast(e.message, true));
  });
  $('extCopy').addEventListener('click', () => copyText($('extCode').textContent));
  $('extReset').addEventListener('click', () => {
    if (!confirm(t('ext_confirm_reset'))) return;
    api('POST', '/api/extension/reset').then((r) => showPairing(r.code)).catch((e) => toast(e.message, true));
  });
  $('copyLog').addEventListener('click', () => copyText($('logView').innerText));
  $('quitBtn').addEventListener('click', async () => {
    if (!confirm(t('confirm_quit'))) return;
    try { await api('POST', '/api/quit'); } catch (e) { /* it may already be gone */ }
    stopped = true;
    $('offlineBanner').hidden = true;
    document.body.textContent = '';
    const done = el('div', 'banner', t('quit_done'));
    document.body.append(done);
  });
  if (/Windows/i.test(navigator.userAgent) && storageGet('pvpn-hint-dismissed') !== '1') {
    $('trayHint').hidden = false;
  }
  $('dismissHint').addEventListener('click', () => {
    $('trayHint').hidden = true;
    storageSet('pvpn-hint-dismissed', '1');
  });

  // Drag and drop import anywhere in the window.
  let dragDepth = 0;
  const hasFiles = (e) => e.dataTransfer && Array.from(e.dataTransfer.types || []).includes('Files');
  window.addEventListener('dragenter', (e) => {
    if (!hasFiles(e)) return;
    e.preventDefault();
    dragDepth++;
    $('dropOverlay').hidden = false;
  });
  window.addEventListener('dragover', (e) => { if (hasFiles(e)) e.preventDefault(); });
  window.addEventListener('dragleave', (e) => {
    if (!hasFiles(e)) return;
    if (--dragDepth <= 0) { dragDepth = 0; $('dropOverlay').hidden = true; }
  });
  window.addEventListener('drop', (e) => {
    if (!hasFiles(e)) return;
    e.preventDefault();
    dragDepth = 0;
    $('dropOverlay').hidden = true;
    const files = Array.from(e.dataTransfer.files || []);
    if (files.length) importFiles(files);
  });

  applyLang();
  refreshSettings().then(() => Promise.all([refreshServers(), refreshStatus()]));
  setInterval(() => { if (!document.hidden && !stopped) refreshStatus(); }, 1000);
  setInterval(() => { if (!document.hidden && !stopped) refreshServers(); }, 5000);
  setInterval(() => { if (!document.hidden && !stopped) pollLogs(); }, 2000);
  document.addEventListener('visibilitychange', () => { if (!document.hidden && !stopped) { refreshStatus(); refreshServers(); } });
})();
