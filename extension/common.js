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

/** Parses "pvpn:47800:<32 hex>" (or just the 32 hex digits). */
function parsePairingCode(text) {
  const s = String(text || '').trim();
  let m = /^pvpn:(\d{1,5}):([0-9a-f]{32})$/i.exec(s);
  if (m) {
    const port = Number(m[1]);
    if (port >= 1 && port <= 65535) return { port, token: m[2].toLowerCase() };
    return null;
  }
  m = /^([0-9a-f]{32})$/i.exec(s);
  return m ? { port: DEFAULT_PORT, token: m[1].toLowerCase() } : null;
}

/** Only a proxy on this computer is ever used. */
function validProxy(addr) {
  const m = /^127\.0\.0\.1:(\d{1,5})$/.exec(String(addr || ''));
  return m && Number(m[1]) >= 1 && Number(m[1]) <= 65535 ? addr : null;
}

async function getState() {
  const s = await ext.storage.local.get(['pairing', 'prefs', 'last', 'route']);
  return {
    pairing: s.pairing || null,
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
 * Calls the PortableVPN app on 127.0.0.1. The last known port is tried
 * first, then the app's fixed port range (it moves when a port is busy).
 */
async function apiRequest(method, path, body, pairingOverride) {
  const pairing = pairingOverride || (await getState()).pairing;
  if (!pairing) throw new ApiError('not_paired');
  const ports = [pairing.port];
  for (let p = DEFAULT_PORT; p < DEFAULT_PORT + PORT_RANGE; p++) if (!ports.includes(p)) ports.push(p);
  let rejected = false;
  for (const port of ports) {
    let res;
    try {
      res = await fetch(`http://127.0.0.1:${port}${path}`, {
        method,
        headers: Object.assign({ 'X-PVPN-Ext-Token': pairing.token },
          body !== undefined ? { 'Content-Type': 'application/json' } : {}),
        body: body !== undefined ? JSON.stringify(body) : undefined,
        cache: 'no-store',
        signal: AbortSignal.timeout(4000),
      });
    } catch (e) {
      continue; // nothing listening on this port
    }
    let data = null;
    try { data = await res.json(); } catch (e) { /* not JSON: not our app */ }
    if (res.status === 403 && data && data.code === 'bad_ext_token') {
      rejected = true; // a PortableVPN, but not paired with us (code renewed?)
      continue;
    }
    if (!data || (res.ok && path === '/api/ext/ping' && data.app !== 'PortableVPN')) continue;
    if (!res.ok) throw new ApiError(data.code || 'http_' + res.status, data.error);
    if (!pairingOverride && port !== pairing.port) {
      await ext.storage.local.set({ pairing: { port, token: pairing.token } });
    }
    return data;
  }
  throw new ApiError(rejected ? 'bad_ext_token' : 'offline');
}

/**
 * Decides where this browser's traffic goes: the app's proxy address, or
 * null for a direct connection.
 */
function decideRoute(pairing, prefs, last) {
  if (!pairing || !prefs.route) return null;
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
