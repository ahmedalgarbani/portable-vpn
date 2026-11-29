'use strict';
/* global IS_FIREFOX, ext, msg, getState, apiRequest, parsePairingCode */
(() => {
  const $ = (id) => document.getElementById(id);
  // Direction and language come from the translation actually used, which
  // can differ from the browser's UI language.
  const uiLang = msg('langCode') === 'ar' ? 'ar' : 'en';
  document.documentElement.lang = uiLang;
  document.documentElement.dir = msg('textDir') === 'rtl' ? 'rtl' : 'ltr';
  document.querySelectorAll('[data-msg]').forEach((el) => { el.textContent = msg(el.dataset.msg); });

  // Keep names and addresses readable inside Arabic text.
  const iso = (v) => '⁨' + String(v) + '⁩';
  let regionNames = null;
  function countryName(cc) {
    if (!cc) return '';
    try {
      regionNames = regionNames || new Intl.DisplayNames([uiLang], { type: 'region' });
      return regionNames.of(cc) || cc;
    } catch (e) {
      return cc;
    }
  }

  let status = null;
  let servers = [];
  let lastSeen = '';
  let userPicked = false;
  let unpairArmed = false;

  function show(view) {
    for (const v of ['viewLoading', 'viewPair', 'viewOffline', 'viewMain']) $(v).hidden = v !== view;
    $('foot').hidden = view === 'viewPair' || view === 'viewLoading';
    $('dashBtn').hidden = view !== 'viewMain';
  }

  function setChip(kind) {
    const chip = $('chip');
    if (!kind) { chip.hidden = true; return; }
    chip.hidden = false;
    chip.dataset.state = kind;
    chip.textContent = msg({
      connected: 'chipConnected', connecting: 'chipConnecting', unhealthy: 'chipUnhealthy',
      disconnected: 'chipOff', blocked: 'chipBlocked',
    }[kind]);
  }

  // Ask the background script to re-check and apply the routing now.
  async function background(force) {
    try {
      await ext.runtime.sendMessage({ type: 'refresh', force: !!force });
    } catch (e) { /* the 30 s alarm will catch up */ }
  }

  function viewState(st) {
    if (st.state === 'connected') return st.healthy ? 'connected' : 'unhealthy';
    if (st.state === 'connecting') return 'connecting';
    return 'disconnected';
  }

  async function loadServers() {
    try {
      servers = await apiRequest('GET', '/api/ext/servers');
    } catch (e) {
      servers = [];
    }
    const sel = $('serverSelect');
    const keep = sel.value;
    sel.textContent = '';
    for (const s of servers) {
      const o = document.createElement('option');
      o.value = s.id;
      let label = s.name;
      if (s.country) label += ' — ' + countryName(s.country);
      if (s.secure_core && s.entry_country) label += ' (Secure Core ' + countryName(s.entry_country) + ')';
      if (s.free) label += ' · ' + msg('free');
      o.textContent = label;
      sel.append(o);
    }
    if (keep && servers.some((s) => s.id === keep)) sel.value = keep;
    $('noServers').hidden = servers.length > 0;
    sel.disabled = servers.length === 0;
  }

  async function poll() {
    try {
      status = await apiRequest('GET', '/api/ext/status');
    } catch (e) {
      status = null;
      if (e.code === 'not_paired') {
        setChip(null);
        show('viewPair');
        return;
      }
      const { prefs } = await getState();
      const blocked = prefs.route && prefs.kill;
      $('offlineRejected').hidden = e.code !== 'bad_ext_token';
      $('offlineKill').hidden = !blocked;
      setChip(blocked ? 'blocked' : null);
      show('viewOffline');
      if (lastSeen !== 'offline') { lastSeen = 'offline'; background(); }
      return;
    }
    if (status.servers !== servers.length) await loadServers();
    await render();
    show('viewMain');
    // Let the background apply the routing as soon as the state changes.
    const seen = status.state + '/' + status.healthy;
    if (seen !== lastSeen) { lastSeen = seen; background(); }
  }

  async function render() {
    const st = status;
    if (!st) return;
    const vs = viewState(st);
    const { prefs } = await getState();
    const active = st.state === 'connected' || st.state === 'connecting';
    $('hero').dataset.state = vs;
    const blocked = !active && prefs.route && prefs.kill;
    setChip(blocked ? 'blocked' : vs);

    let title;
    if (vs === 'connected') title = msg('stateConnected');
    else if (vs === 'unhealthy') title = msg('stateUnhealthy');
    else if (vs === 'connecting') title = st.reconnecting ? msg('stateReconnecting') : msg('stateConnecting');
    else title = msg('stateDisconnected');
    $('stateText').textContent = title;
    const label = vs === 'disconnected' ? msg('connect') : vs === 'connecting' ? msg('cancel') : msg('disconnect');
    $('powerBtn').title = label;
    $('powerBtn').setAttribute('aria-label', label);

    if (active && st.server) {
      $('subText').textContent = iso(st.server.name) + (st.server.country ? ' · ' + countryName(st.server.country) : '');
    } else {
      $('subText').textContent = servers.length ? msg('subDisconnected') : '';
    }

    const sel = $('serverSelect');
    if (active && st.server && !userPicked && servers.some((s) => s.id === st.server.id)) sel.value = st.server.id;

    const err = st.error_code ? (st.error_code === 'no_handshake' ? msg('errNoHandshake') : msg('errConnect')) : '';
    $('errorText').textContent = err;
    $('errorText').hidden = !err;

    if (st.state === 'connected') {
      $('ipRow').hidden = false;
      if (st.ip_state === 'done' && st.ip && st.ip.ip) {
        $('ipText').textContent = iso(st.ip.ip) + (st.ip.country ? ' · ' + countryName(st.ip.country) : '');
      } else if (st.ip_state === 'failed') {
        $('ipRow').hidden = true;
      } else {
        $('ipText').textContent = msg('checking');
      }
    } else {
      $('ipRow').hidden = true;
    }

    $('routeToggle').checked = prefs.route;
    $('webrtcToggle').checked = prefs.webrtc;
    $('killToggle').checked = prefs.kill;
    $('webrtcToggle').disabled = !prefs.route;
    $('killToggle').disabled = !prefs.route;
    let note;
    if (!prefs.route) note = msg('routeOff');
    else if (active) note = msg('routeOn');
    else if (prefs.kill) note = msg('killActive');
    else note = msg('routeWaiting');
    $('routeNote').textContent = note;

    if (!IS_FIREFOX) {
      try {
        const d = await chrome.proxy.settings.get({});
        $('controlWarn').hidden = !(d.levelOfControl === 'controlled_by_other_extensions' || d.levelOfControl === 'not_controllable');
      } catch (e) { /* ignore */ }
    } else {
      try {
        const ok = await ext.permissions.contains({ origins: ['<all_urls>'] });
        $('permWarn').hidden = ok || !prefs.route;
      } catch (e) { /* ignore */ }
    }
  }

  function showError(text) {
    $('errorText').textContent = text;
    $('errorText').hidden = false;
  }

  // ---------- actions ----------

  $('powerBtn').addEventListener('click', async () => {
    if (!status) return;
    const btn = $('powerBtn');
    btn.disabled = true;
    try {
      if (status.state === 'disconnected') {
        const id = $('serverSelect').value;
        if (!id) return;
        status = await apiRequest('POST', '/api/ext/connect', { id });
      } else {
        status = await apiRequest('POST', '/api/ext/disconnect');
        userPicked = false;
      }
      await render();
      await background();
    } catch (e) {
      showError(e.message || msg('errConnect'));
    } finally {
      btn.disabled = false;
    }
  });

  $('serverSelect').addEventListener('change', async (e) => {
    userPicked = true;
    if (status && status.state !== 'disconnected') {
      try {
        status = await apiRequest('POST', '/api/ext/connect', { id: e.target.value });
        await render();
        await background();
      } catch (err) {
        showError(err.message || msg('errConnect'));
      }
    }
  });

  async function setPref(key, value) {
    const { prefs } = await getState();
    prefs[key] = value;
    await ext.storage.local.set({ prefs });
    await background();
    await render();
  }
  $('routeToggle').addEventListener('change', (e) => setPref('route', e.target.checked));
  $('webrtcToggle').addEventListener('change', (e) => setPref('webrtc', e.target.checked));
  $('killToggle').addEventListener('change', (e) => setPref('kill', e.target.checked));

  $('permBtn').addEventListener('click', async () => {
    try {
      await ext.permissions.request({ origins: ['<all_urls>'] });
    } catch (e) { /* refused */ }
    await background(true);
    await render();
  });

  $('dashBtn').addEventListener('click', async () => {
    try {
      const r = await apiRequest('GET', '/api/ext/dashboard');
      if (/^http:\/\/127\.0\.0\.1:\d+\//.test(r.url)) await ext.tabs.create({ url: r.url });
      window.close();
    } catch (e) {
      showError(e.message);
    }
  });

  $('unpairBtn').addEventListener('click', async () => {
    if (!unpairArmed) {
      unpairArmed = true;
      $('unpairBtn').textContent = msg('confirmUnpair');
      setTimeout(() => { unpairArmed = false; $('unpairBtn').textContent = msg('unpair'); }, 4000);
      return;
    }
    await ext.storage.local.remove(['pairing', 'last', 'route']);
    await background(true);
    lastSeen = '';
    setChip(null);
    show('viewPair');
  });

  async function pair() {
    const code = parsePairingCode($('pairInput').value);
    const errEl = $('pairError');
    errEl.hidden = true;
    if (!code) {
      errEl.textContent = msg('pairBadCode');
      errEl.hidden = false;
      return;
    }
    $('pairBtn').disabled = true;
    try {
      await apiRequest('GET', '/api/ext/ping', undefined, code);
      await ext.storage.local.set({ pairing: code });
      $('pairInput').value = '';
      await background(true);
      await poll();
    } catch (e) {
      errEl.textContent = e.code === 'bad_ext_token' ? msg('pairWrongCode') : msg('pairNoApp');
      errEl.hidden = false;
    } finally {
      $('pairBtn').disabled = false;
    }
  }
  $('pairBtn').addEventListener('click', pair);
  $('pairInput').addEventListener('keydown', (e) => { if (e.key === 'Enter') pair(); });
  $('retryBtn').addEventListener('click', poll);

  (async () => {
    const { pairing } = await getState();
    if (!pairing) {
      show('viewPair');
      return;
    }
    await poll();
  })();
  setInterval(() => { if (!$('viewPair').hidden) return; poll(); }, 1500);
})();
