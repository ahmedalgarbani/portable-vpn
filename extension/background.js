'use strict';
/* global IS_FIREFOX, ext, msg, getState, apiRequest, decideRoute, validProxy, isLocalHost, BYPASS_LIST */

// Chrome runs this file as a service worker; Firefox loads common.js first
// through the manifest.
if (typeof importScripts === 'function' && typeof ext === 'undefined') {
  importScripts('common.js');
}

const ALARM = 'pvpn-refresh';
let currentRoute = null; // Firefox: read by the proxy.onRequest listener
const routeReady = ext.storage.local.get('route').then((s) => { currentRoute = s.route || null; });

// ---------- applying the routing decision ----------

async function applyRoute(route, prefs, force) {
  currentRoute = route; // Firefox reads this for every request
  const want = JSON.stringify({ route, webrtc: !!(route && prefs.webrtc) });
  const { applied } = await ext.storage.local.get('applied');
  if (!force && applied === want) return;
  if (!IS_FIREFOX) {
    if (route) {
      const [host, port] = route.split(':');
      await chrome.proxy.settings.set({
        value: {
          mode: 'fixed_servers',
          rules: { singleProxy: { scheme: 'http', host, port: Number(port) }, bypassList: BYPASS_LIST },
        },
        scope: 'regular',
      });
    } else {
      await chrome.proxy.settings.clear({ scope: 'regular' });
    }
  }
  // WebRTC sends UDP outside any proxy and can reveal the real address.
  try {
    if (route && prefs.webrtc) {
      await ext.privacy.network.webRTCIPHandlingPolicy.set({ value: 'disable_non_proxied_udp' });
    } else {
      await ext.privacy.network.webRTCIPHandlingPolicy.clear({});
    }
  } catch (e) {
    console.warn('PortableVPN: cannot change the WebRTC policy', e);
  }
  await ext.storage.local.set({ applied: want });
}

if (IS_FIREFOX) {
  // Firefox decides per request; extension-wide proxy settings would need
  // private-window permission.
  ext.proxy.onRequest.addListener(async (details) => {
    await routeReady;
    if (!currentRoute) return { type: 'direct' };
    let host = '';
    try { host = new URL(details.url).hostname; } catch (e) { /* keep empty */ }
    if (isLocalHost(host)) return { type: 'direct' };
    const [h, p] = currentRoute.split(':');
    return { type: 'http', host: h, port: Number(p) };
  }, { urls: ['<all_urls>'] });
}

// ---------- toolbar icon ----------

async function updateAction(pairing, last, route) {
  const st = last && last.ok ? last.status : null;
  let icon = 'off', text = '', color = '#6b7280', title = msg('stateDisconnected');
  if (!pairing) {
    title = msg('pairTitle');
  } else if (!st) {
    title = msg('appOffline');
    if (route) { icon = 'warn'; text = '!'; color = '#dc2626'; title = msg('killActive'); }
  } else if (st.state === 'connected') {
    icon = st.healthy ? 'on' : 'warn';
    text = route ? 'ON' : '';
    color = st.healthy ? '#16a34a' : '#dc2626';
    title = (st.healthy ? msg('stateConnected') : msg('stateUnhealthy')) + (st.server ? ': ' + st.server.name : '');
  } else if (st.state === 'connecting') {
    icon = 'busy'; text = '…'; color = '#d97706';
    title = st.reconnecting ? msg('stateReconnecting') : msg('stateConnecting');
  } else if (route) {
    icon = 'warn'; text = '!'; color = '#dc2626'; title = msg('killActive');
  }
  await ext.action.setIcon({ path: { 16: `icons/${icon}-16.png`, 32: `icons/${icon}-32.png` } });
  await ext.action.setBadgeText({ text });
  await ext.action.setBadgeBackgroundColor({ color });
  await ext.action.setTitle({ title: 'PortableVPN — ' + title });
}

// ---------- main loop ----------

// Refreshes run one after another, each with fresh data, so a popup action
// is never answered with a status fetched before it.
let chain = Promise.resolve();
function refresh(force) {
  chain = chain.catch(() => {}).then(() => doRefresh(force));
  return chain;
}

async function doRefresh(force) {
  const { pairing, prefs, last: prev } = await getState();
  const last = { ok: false, status: null, at: Date.now(), proxy: (prev && prev.proxy) || null, error: null };
  if (pairing) {
    try {
      last.status = await apiRequest('GET', '/api/ext/status');
      last.ok = true;
      if (validProxy(last.status.proxy_addr)) last.proxy = last.status.proxy_addr;
    } catch (e) {
      last.error = e.code || 'offline';
    }
  } else {
    last.error = 'not_paired';
  }
  const route = decideRoute(pairing, prefs, last);
  await ext.storage.local.set({ last, route });
  await applyRoute(route, prefs, force);
  await updateAction(pairing, last, route);
}

function ensureAlarm() {
  ext.alarms.create(ALARM, { periodInMinutes: 0.5 });
}

ext.alarms.onAlarm.addListener((a) => { if (a.name === ALARM) refresh(false); });
ext.runtime.onStartup.addListener(() => { ensureAlarm(); refresh(true); });
ext.runtime.onInstalled.addListener(() => { ensureAlarm(); refresh(true); });

// When the proxy fails (for example PortableVPN was closed) look again soon.
let lastErrorRefresh = 0;
const onProxyError = () => {
  if (Date.now() - lastErrorRefresh < 5000) return;
  lastErrorRefresh = Date.now();
  refresh(false);
};
if (IS_FIREFOX) ext.proxy.onError.addListener(onProxyError);
else chrome.proxy.onProxyError.addListener(onProxyError);

// The popup asks for a refresh after every action.
ext.runtime.onMessage.addListener((message, sender, sendResponse) => {
  if (message && message.type === 'refresh') {
    refresh(!!message.force).then(() => sendResponse({ ok: true }), (e) => sendResponse({ ok: false, error: String(e) }));
    return true;
  }
  return false;
});
