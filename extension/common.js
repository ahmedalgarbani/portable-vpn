'use strict';
/* Shared by background.js and popup.js (Chrome, Edge and Firefox). */

// Firefox exposes the promise based `browser` namespace; Chrome returns
// promises from `chrome` in Manifest V3.
const IS_FIREFOX = typeof globalThis.browser !== 'undefined' &&
  typeof globalThis.browser.runtime?.getBrowserInfo === 'function';
const ext = IS_FIREFOX ? globalThis.browser : globalThis.chrome;

const DEFAULT_PORT = 47800;
const PORT_RANGE = 10; // the app tries 47800..47809 for its dashboard
const DEFAULT_PREFS = { route: true, webrtc: true, kill: false };

function msg(key) {
  return ext.i18n.getMessage(key) || key;
}

/** Only a proxy on this computer is ever used. */
function validProxy(addr) {
  const m = /^127\.0\.0\.1:(\d{1,5})$/.exec(String(addr || ''));
  return m && Number(m[1]) >= 1 && Number(m[1]) <= 65535 ? addr : null;
}

async function getState() {
  const s = await ext.storage.local.get(['prefs', 'last', 'route']);
  return {
    prefs: Object.assign({}, DEFAULT_PREFS, s.prefs || {}),
    last: s.last || null,
    route: s.route || null,
  };
}

class ApiError extends Error {
  constructor(code, message) {
    super(message || code);
    this.code = code;
  }
}

/**
 * Finds PortableVPN on this computer: the last known port first, then the
 * app's fixed range (it moves up when a port is busy). No pairing is
 * needed; the app only accepts these calls from browser extensions.
 */
async function findApp() {
  const { port: saved } = await ext.storage.local.get('port');
  const ports = saved ? [saved] : [];
  for (let p = DEFAULT_PORT; p < DEFAULT_PORT + PORT_RANGE; p++) if (!ports.includes(p)) ports.push(p);
  for (const port of ports) {
    try {
      const res = await fetch(`http://127.0.0.1:${port}/api/ext/ping`, {
        cache: 'no-store', signal: AbortSignal.timeout(2000),
      });
      if (!res.ok) continue;
      const data = await res.json();
      if (data && data.app === 'PortableVPN') {
        if (port !== saved) await ext.storage.local.set({ port });
        return port;
      }
    } catch (e) { /* nothing, or something else, on this port */ }
  }
  return null;
}

/** Calls the PortableVPN app; looks for it again if it moved or stopped. */
async function apiRequest(method, path, body) {
  let { port } = await ext.storage.local.get('port');
  for (let attempt = 0; attempt < 2; attempt++) {
    if (!port || attempt === 1) {
      port = await findApp();
      if (!port) break;
    }
    let res;
    try {
      res = await fetch(`http://127.0.0.1:${port}${path}`, {
        method,
        headers: body !== undefined ? { 'Content-Type': 'application/json' } : {},
        body: body !== undefined ? JSON.stringify(body) : undefined,
        cache: 'no-store',
        signal: AbortSignal.timeout(4000),
      });
    } catch (e) {
      continue; // not listening any more
    }
    let data = null;
    try { data = await res.json(); } catch (e) { /* not our app */ }
    if (!data || res.status === 404) continue;
    if (!res.ok) throw new ApiError(data.code || 'http_' + res.status, data.error);
    return data;
  }
  throw new ApiError('offline');
}

/**
 * Decides where this browser's traffic goes: the app's proxy address, or
 * null for a direct connection.
 */
function decideRoute(prefs, last) {
  if (!prefs.route) return null;
  const st = last && last.ok ? last.status : null;
  const active = !!st && (st.state === 'connected' || st.state === 'connecting');
  const addr = validProxy(st && st.proxy_addr) || validProxy(last && last.proxy) || '127.0.0.1:1080';
  if (active) return addr;
  // Kill switch: keep pointing at PortableVPN, which refuses traffic while
  // the VPN is off, so nothing leaves the browser unprotected.
  if (prefs.kill) return addr;
  return null;
}

/** Addresses that never go through the VPN. */
function isLocalHost(host) {
  host = String(host || '').toLowerCase().replace(/^\[|\]$/g, '');
  if (!host || host === 'localhost' || host.endsWith('.localhost') || host === '::1') return true;
  if (!host.includes('.') && !host.includes(':')) return true; // intranet names
  const m = /^(\d+)\.(\d+)\.(\d+)\.(\d+)$/.exec(host);
  if (m) {
    const a = Number(m[1]), b = Number(m[2]);
    return a === 127 || a === 10 || (a === 172 && b >= 16 && b <= 31) || (a === 192 && b === 168) ||
      (a === 169 && b === 254) || a === 0;
  }
  return false;
}

const BYPASS_LIST = ['<local>', 'localhost', '127.0.0.1', '[::1]', '10.0.0.0/8', '172.16.0.0/12',
  '192.168.0.0/16', '169.254.0.0/16'];
