'use strict';
// PortableVPN for VS Code and Antigravity.
//
// The shared engine (portablevpn-engine, shipped in bin/) runs WireGuard in
// user space and offers it as a local HTTP+SOCKS5 proxy on 127.0.0.1. This
// extension points the editor at that proxy:
//   - the editor itself: the http.proxy setting (extension host, marketplace,
//     sign-in, AI extensions);
//   - programs the editor starts (Antigravity's Go language_server, which
//     ignores the Windows proxy setting, language servers, git…):
//     HTTP_PROXY / HTTPS_PROXY in the extension host's environment;
//   - integrated terminals: the same variables through the terminal
//     environment collection;
//   - optionally the Windows user environment, so Antigravity's agent has
//     the proxy from its very first request after a restart.
// When the user switches the VPN off, the engine lets proxied traffic go out
// directly (or blocks it with the kill switch), so programs that were
// pointed at it keep working.

const vscode = require('vscode');
const cp = require('child_process');
const path = require('path');
const { Engine, engineBinary } = require('./engine');

const t = vscode.l10n.t;
const PROXY_VARS = ['HTTP_PROXY', 'HTTPS_PROXY', 'http_proxy', 'https_proxy'];
const NO_PROXY_HOSTS = ['localhost', '127.0.0.1', '::1'];
const MAX_CONF_SIZE = 64 * 1024;

/** @type {vscode.ExtensionContext} */
let ctx;
/** @type {Engine} */
let engine;
/** @type {vscode.LogOutputChannel} */
let out;
/** @type {vscode.StatusBarItem} */
let bar;

let status = null; // last status from the engine
let statusSeq = 0; // its number: older snapshots can arrive late
let servers = [];
let intent = false; // the user wants the VPN on
let awaitingConnect = false;
let envAtStartup = false; // proxy variables were in place when this window started
let reloadPrompted = false;
let lastErrorShown = '';
let reconnectTimer = null;
let reconnectDelay = 1000;
let engineProblem = ''; // why the engine is not available

const cfg = () => vscode.workspace.getConfiguration('portableVpn');
const isWindows = process.platform === 'win32';
const isAntigravity = () =>
  /antigravity/i.test(vscode.env.appName || '') || /antigravity/i.test(vscode.env.uriScheme || '');

function proxyUrl() {
  if (engine && engine.hello && engine.hello.proxy) {
    return 'http://' + engine.hello.proxy;
  }
  return `http://127.0.0.1:${cfg().get('proxyPort', 1090)}`;
}

// ---------------------------------------------------------------- activate

function activate(context) {
  ctx = context;
  intent = context.globalState.get('intent', false);

  // First, before other extensions start their helper programs (for
  // example Antigravity's agent): put the proxy into this process's
  // environment so that they inherit it.
  const c = cfg();
  if (c.get('routeProcesses', true) && ((intent && c.get('autoConnect', true)) || c.get('killSwitch', false))) {
    setProcessEnv(proxyUrl());
  }
  envAtStartup = process.env.HTTPS_PROXY === proxyUrl();

  out = vscode.window.createOutputChannel('PortableVPN', { log: true });
  bar = vscode.window.createStatusBarItem('portableVpn.status', vscode.StatusBarAlignment.Left, 50);
  bar.name = 'PortableVPN';
  bar.command = 'portableVpn.menu';
  context.subscriptions.push(out, bar);
  context.environmentVariableCollection.persistent = false;
  updateBar();
  bar.show();

  const binary = engineBinary(context.extensionPath);
  engine = new Engine({
    binary,
    dataDir: context.globalStorageUri.fsPath,
    port: c.get('proxyPort', 1090),
    log: (m) => out.info(m),
  });
  engine.on('hello', (h) => out.info(`Engine ${h.version} (pid ${h.pid}), proxy ${h.proxy}`));
  engine.on('connected', onEngineConnected);
  engine.on('disconnected', onEngineLost);
  engine.on('status', onStatus);
  engine.on('servers', (list) => {
    servers = list.filter((s) => s.kind === 'wireguard');
    updateBar();
  });
  engine.on('log', (lines) => {
    for (const l of lines) {
      const fn = l.level === 'error' ? out.error : l.level === 'warn' ? out.warn : out.info;
      fn.call(out, l.text);
    }
  });

  const reg = (id, fn) => context.subscriptions.push(vscode.commands.registerCommand(id, fn));
  reg('portableVpn.menu', showMenu);
  reg('portableVpn.connect', () => pickAndConnect());
  reg('portableVpn.disconnect', disconnect);
  reg('portableVpn.toggle', () => (isOn() ? disconnect() : connect('')));
  reg('portableVpn.import', importFiles);
  reg('portableVpn.importAndConnect', importAndConnect);
  reg('portableVpn.delete', deleteServer);
  reg('portableVpn.checkIp', checkIp);
  reg('portableVpn.showLog', () => out.show());
  reg('portableVpn.reloadForAgent', () => vscode.commands.executeCommand('workbench.action.reloadWindow'));
  reg('portableVpn.settings', () =>
    vscode.commands.executeCommand('workbench.action.openSettings', '@ext:portablevpn.portablevpn'),
  );
  context.subscriptions.push(vscode.workspace.onDidChangeConfiguration(onConfigChange));

  if (!binary) {
    engineProblem = t('This build of the extension has no VPN engine for {0}.', `${process.platform}-${process.arch}`);
    clearProcessEnv();
    updateBar();
    return;
  }
  // Undo Windows variables left behind when the option was switched off
  // or the editor crashed.
  if (isWindows && !(c.get('windowsUserEnvironment', false) && intent)) {
    setWindowsUserEnv(false);
  }
  startEngine();
}

async function deactivate() {
  if (!engine) {
    return;
  }
  const keep = isWindows && cfg().get('windowsUserEnvironment', false) && intent;
  try {
    if (engine.isConnected) {
      const r = await engine.callNow('release', {}, 2000);
      // The last window is closing and the engine will stop: the editor's
      // settings must not keep pointing at a proxy that is gone.
      if (r && r.others === 0 && !keep) {
        await restoreEditorProxy();
      }
    }
  } catch (_) {
    // closing anyway
  }
  engine.dispose();
}

// ------------------------------------------------------------------ engine

async function startEngine() {
  try {
    await engine.ensure();
    engineProblem = '';
    reconnectDelay = 1000;
  } catch (err) {
    engineProblem = err.code === 'portbusy'
      ? t('Port {0} is used by another program. Choose another port in the PortableVPN settings.', String(engine.port))
      : t('The VPN engine could not start: {0}', err.message);
    out.error(`Engine: ${err.message}`);
    // Do not leave programs pointed at a proxy that does not exist.
    clearProcessEnv();
    await applyRouting(false);
    updateBar();
    if (err.code === 'portbusy' || err.code === 'start') {
      const choice = await vscode.window.showErrorMessage(engineProblem, t('Settings'), t('Show log'));
      if (choice === t('Settings')) {
        vscode.commands.executeCommand('portableVpn.settings');
      } else if (choice === t('Show log')) {
        out.show();
      }
    } else {
      scheduleReconnect();
    }
  }
}

function scheduleReconnect() {
  if (reconnectTimer) {
    return;
  }
  reconnectTimer = setTimeout(() => {
    reconnectTimer = null;
    startEngine();
  }, reconnectDelay);
  reconnectDelay = Math.min(reconnectDelay * 2, 30000);
}

async function onEngineConnected() {
  statusSeq = 0; // a new engine counts from 1 again
  const h = engine.hello;
  const want = cfg().get('proxyPort', 1090);
  if (h && h.proxy && !h.proxy.endsWith(':' + want)) {
    out.warn(`The running engine uses ${h.proxy}; the setting says port ${want}. It changes when the engine restarts.`);
  }
  await pushSettings();
  // Restore the VPN after a crash of the engine or a restart of the editor.
  if (intent) {
    if (cfg().get('autoConnect', true)) {
      const st = status || (await engine.callNow('status').catch(() => null));
      if (st && st.state === 'disconnected') {
        connect('');
      } else {
        await applyRouting(true);
      }
    } else {
      setIntent(false);
      await applyRouting(cfg().get('killSwitch', false));
    }
  } else {
    await applyRouting(cfg().get('killSwitch', false));
  }
}

function onEngineLost() {
  status = null;
  out.warn('Lost the connection to the VPN engine; restarting it');
  updateBar();
  scheduleReconnect();
}

async function pushSettings() {
  const c = cfg();
  try {
    await engine.callNow('settings', {
      settings: {
        kill_switch: c.get('killSwitch', false),
        keep_running: isWindows && c.get('windowsUserEnvironment', false),
        port_mode: String(c.get('serverPort', 'auto') || 'auto').trim().toLowerCase(),
      },
    });
  } catch (err) {
    vscode.window.showErrorMessage(t('PortableVPN settings: {0}', err.message));
  }
}

async function onConfigChange(e) {
  if (!e.affectsConfiguration('portableVpn')) {
    return;
  }
  if (e.affectsConfiguration('portableVpn.proxyPort')) {
    const port = cfg().get('proxyPort', 1090);
    if (port !== engine.port) {
      engine.port = port;
      const choice = await vscode.window.showInformationMessage(
        t('Restart the VPN engine now to use port {0}? The VPN reconnects by itself.', String(port)),
        t('Restart'),
      );
      if (choice === t('Restart')) {
        await restartEngine();
      }
    }
  }
  if (engine.isConnected) {
    await pushSettings();
  }
  if (e.affectsConfiguration('portableVpn.windowsUserEnvironment') && isWindows && !cfg().get('windowsUserEnvironment')) {
    setWindowsUserEnv(false);
  }
  // intent, not the last status: that may still be on its way.
  await applyRouting(intent || cfg().get('killSwitch', false));
}

async function restartEngine() {
  const wasOn = intent;
  await restoreEditorProxy();
  try {
    await engine.callNow('stop', {}, 5000);
  } catch (_) {
    // already gone
  }
  await new Promise((r) => setTimeout(r, 1500));
  clearProcessEnv();
  if (wasOn && cfg().get('routeProcesses', true)) {
    setProcessEnv(proxyUrlFor(engine.port));
  }
  await startEngine();
}

const proxyUrlFor = (port) => `http://127.0.0.1:${port}`;

// ------------------------------------------------------------ connect/off

function isOn() {
  return !!status && status.state !== 'disconnected';
}

function setIntent(on) {
  intent = on;
  ctx.globalState.update('intent', on);
}

async function connect(serverId) {
  if (engineProblem && !engine.isConnected) {
    await startEngine();
    if (!engine.isConnected) {
      return;
    }
  }
  if (!serverId && servers.length === 0) {
    const choice = await vscode.window.showInformationMessage(
      t('Import a WireGuard .conf file first (for Proton VPN: account.protonvpn.com → Downloads → WireGuard configuration).'),
      t('Import…'),
    );
    if (choice) {
      await importFiles(true);
    }
    return;
  }
  setIntent(true);
  awaitingConnect = true;
  try {
    // Point everything at the proxy first: until the tunnel is up the
    // proxy holds traffic back instead of letting it out unprotected.
    await applyRouting(true);
    await engine.call('connect', { server: serverId || '' });
  } catch (err) {
    setIntent(false);
    await applyRouting(cfg().get('killSwitch', false));
    vscode.window.showErrorMessage(t('Could not connect: {0}', err.message));
  } finally {
    awaitingConnect = false;
  }
}

async function disconnect() {
  setIntent(false);
  try {
    await engine.call('disconnect');
  } catch (err) {
    out.warn(`disconnect: ${err.message}`);
  }
  await applyRouting(cfg().get('killSwitch', false));
  if (isWindows && cfg().get('windowsUserEnvironment', false)) {
    setWindowsUserEnv(false);
  }
}

function onStatus(st, seq) {
  if (typeof seq === 'number') {
    if (seq < statusSeq) {
      return; // taken before one we already have
    }
    statusSeq = seq;
  }
  const prev = status;
  status = st;
  if (!awaitingConnect) {
    if (st.state === 'disconnected' && intent && prev && prev.state !== 'disconnected') {
      // Failed, or switched off in another window. (A freshly started
      // engine is disconnected too: onEngineConnected reconnects it.)
      setIntent(false);
      applyRouting(cfg().get('killSwitch', false));
      if (isWindows && cfg().get('windowsUserEnvironment', false)) {
        setWindowsUserEnv(false);
      }
    } else if (st.state !== 'disconnected' && !intent) {
      // Switched on in another window.
      setIntent(true);
      applyRouting(true);
    }
  }
  if (st.state === 'disconnected' && st.error && (!prev || prev.state !== 'disconnected')) {
    const key = st.error_code + st.error;
    if (key !== lastErrorShown) {
      lastErrorShown = key;
      showConnectError(st);
    }
  }
  if (st.state === 'connected' && (!prev || prev.state !== 'connected')) {
    lastErrorShown = '';
    afterConnected();
  }
  updateBar();
}

async function showConnectError(st) {
  let msg;
  if (st.error_code === 'no_handshake') {
    msg = t('The server did not answer. The network may block VPN (UDP) traffic, the server may be busy, or this configuration was deleted in your Proton account. Try another server.');
  } else if (st.error_code === 'resolve') {
    msg = t("Could not find the server's address: {0}", st.error);
  } else {
    msg = t('Could not connect: {0}', st.error);
  }
  const choice = await vscode.window.showErrorMessage(msg, t('Other server…'), t('Show log'));
  if (choice === t('Other server…')) {
    pickAndConnect();
  } else if (choice === t('Show log')) {
    out.show();
  }
}

async function afterConnected() {
  if (isWindows && cfg().get('windowsUserEnvironment', false)) {
    setWindowsUserEnv(true);
  }
  // Programs started before the VPN (Antigravity's agent above all) do not
  // have the proxy in their environment: a window reload fixes that, and
  // the engine keeps the VPN up during the reload.
  if (
    isAntigravity() &&
    !envAtStartup &&
    !reloadPrompted &&
    cfg().get('routeProcesses', true) &&
    !ctx.globalState.get('noReloadPrompt', false)
  ) {
    reloadPrompted = true;
    const reload = t('Reload window');
    const never = t("Don't ask again");
    const choice = await vscode.window.showInformationMessage(
      t("Connected. Antigravity's AI agent was started before the VPN, so it does not use it yet. Reload the window to send it through the VPN (the VPN stays connected)."),
      reload,
      never,
    );
    if (choice === reload) {
      vscode.commands.executeCommand('workbench.action.reloadWindow');
    } else if (choice === never) {
      ctx.globalState.update('noReloadPrompt', true);
    }
  }
}

// ----------------------------------------------------------------- routing

let routingQueue = Promise.resolve();

/** Points the editor at the proxy (on) or restores it (off). Serialised. */
function applyRouting(on) {
  routingQueue = routingQueue.then(() => doApplyRouting(on)).catch((err) => out.error(`routing: ${err.message}`));
  return routingQueue;
}

async function doApplyRouting(on) {
  const c = cfg();
  const url = proxyUrl();

  if (on && c.get('routeProcesses', true)) {
    setProcessEnv(url);
  }
  // Otherwise the variables stay: the engine sends their traffic out
  // directly while the VPN is off (programs started earlier still use them).

  const coll = ctx.environmentVariableCollection;
  if (on && c.get('routeTerminals', true)) {
    coll.description = t('PortableVPN: new terminals use the VPN');
    for (const k of PROXY_VARS) {
      coll.replace(k, url);
    }
    for (const k of ['NO_PROXY', 'no_proxy']) {
      const existing = process.env[k];
      if (existing && existing !== NO_PROXY_HOSTS.join(',')) {
        coll.append(k, ',' + NO_PROXY_HOSTS.join(','));
      } else {
        coll.replace(k, NO_PROXY_HOSTS.join(','));
      }
    }
  } else {
    coll.clear();
  }

  if (on && c.get('routeEditor', true)) {
    await setEditorProxy(url);
  } else {
    await restoreEditorProxy();
  }
}

async function setEditorProxy(url) {
  const http = vscode.workspace.getConfiguration('http');
  const G = vscode.ConfigurationTarget.Global;
  const saved = ctx.globalState.get('savedHttp');
  const curProxy = http.inspect('proxy').globalValue;
  const curSupport = http.inspect('proxySupport').globalValue;
  const curNoProxy = http.inspect('noProxy') ? http.inspect('noProxy').globalValue : undefined;
  if (curProxy === url && saved) {
    return; // already done (possibly by another window)
  }
  if (!saved) {
    await ctx.globalState.update('savedHttp', {
      proxy: isOurProxy(curProxy) ? null : curProxy === undefined ? null : curProxy,
      proxySupport: curSupport === undefined ? null : curSupport,
      noProxy: curNoProxy === undefined ? null : curNoProxy,
    });
  }
  await http.update('proxy', url, G);
  const support = http.get('proxySupport');
  if (support === 'off' || support === 'fallback') {
    await http.update('proxySupport', 'override', G);
  }
  const list = Array.isArray(curNoProxy) ? curNoProxy.slice() : [];
  let added = false;
  for (const h of NO_PROXY_HOSTS) {
    if (!list.includes(h)) {
      list.push(h);
      added = true;
    }
  }
  if (added) {
    await http.update('noProxy', list, G);
  }
  out.info(`Editor proxy set to ${url}`);
}

async function restoreEditorProxy() {
  const saved = ctx.globalState.get('savedHttp');
  const http = vscode.workspace.getConfiguration('http');
  const G = vscode.ConfigurationTarget.Global;
  const cur = http.inspect('proxy').globalValue;
  if (!saved && !isOurProxy(cur)) {
    return;
  }
  if (isOurProxy(cur)) {
    await http.update('proxy', saved && saved.proxy !== null ? saved.proxy : undefined, G);
  }
  if (saved) {
    await http.update('proxySupport', saved.proxySupport === null ? undefined : saved.proxySupport, G);
    await http.update('noProxy', saved.noProxy === null ? undefined : saved.noProxy, G);
    await ctx.globalState.update('savedHttp', undefined);
  }
  out.info('Editor proxy setting restored');
}

function isOurProxy(v) {
  if (typeof v !== 'string') {
    return false;
  }
  return v === proxyUrl() || v === proxyUrlFor(cfg().get('proxyPort', 1090)) || v === proxyUrlFor(engine ? engine.port : 0);
}

function setProcessEnv(url) {
  for (const k of PROXY_VARS) {
    process.env[k] = url;
  }
  for (const k of ['NO_PROXY', 'no_proxy']) {
    const cur = process.env[k];
    const parts = cur ? cur.split(',').map((s) => s.trim()).filter(Boolean) : [];
    for (const h of NO_PROXY_HOSTS) {
      if (!parts.includes(h)) {
        parts.push(h);
      }
    }
    process.env[k] = parts.join(',');
  }
}

function clearProcessEnv() {
  for (const k of PROXY_VARS) {
    if (isOurProxy(process.env[k])) {
      delete process.env[k];
    }
  }
}

/**
 * Sets (or removes) HTTP_PROXY / HTTPS_PROXY / NO_PROXY of the Windows
 * user. No admin rights are needed; programs started afterwards (also
 * Antigravity itself) inherit them. Only our own values are ever removed,
 * and a NO_PROXY the user already has is left alone.
 */
function setWindowsUserEnv(on) {
  if (!isWindows) {
    return;
  }
  let url;
  if (on) {
    const port = engine && engine.hello && engine.hello.proxy
      ? Number(engine.hello.proxy.split(':').pop())
      : cfg().get('proxyPort', 1090);
    if (!Number.isInteger(port)) {
      return;
    }
    url = proxyUrlFor(port);
    ctx.globalState.update('windowsEnvUrl', url);
  } else {
    // Remove exactly what we set, never another local proxy of the user.
    url = ctx.globalState.get('windowsEnvUrl');
    if (!/^http:\/\/127\.0\.0\.1:\d+$/.test(url || '')) {
      return;
    }
    ctx.globalState.update('windowsEnvUrl', undefined);
  }
  const noProxy = NO_PROXY_HOSTS.join(',');
  const script = on
    ? `$u='${url}'; foreach($k in 'HTTP_PROXY','HTTPS_PROXY'){ if([Environment]::GetEnvironmentVariable($k,'User') -ne $u){ [Environment]::SetEnvironmentVariable($k,$u,'User') } }; ` +
      `if(-not [Environment]::GetEnvironmentVariable('NO_PROXY','User')){ [Environment]::SetEnvironmentVariable('NO_PROXY','${noProxy}','User') }`
    : `$u='${url}'; foreach($k in 'HTTP_PROXY','HTTPS_PROXY'){ if([Environment]::GetEnvironmentVariable($k,'User') -eq $u){ [Environment]::SetEnvironmentVariable($k,$null,'User') } }; ` +
      `if([Environment]::GetEnvironmentVariable('NO_PROXY','User') -eq '${noProxy}'){ [Environment]::SetEnvironmentVariable('NO_PROXY',$null,'User') }`;
  // SetEnvironmentVariable(..., 'User') also tells running programs
  // (Explorer, so the Start menu) about the change.
  cp.execFile(
    'powershell.exe',
    ['-NoProfile', '-NonInteractive', '-ExecutionPolicy', 'Bypass', '-Command', script],
    { windowsHide: true, timeout: 60000 },
    (err) => {
      if (err) {
        out.warn(`Windows user environment: ${err.message}`);
      } else {
        out.info(on ? `Windows user proxy variables set to ${url}` : 'Windows user proxy variables removed');
      }
    },
  );
}

// ---------------------------------------------------------------------- UI

function serverLabel(s) {
  return s ? s.name || s.id : '';
}

function flag(cc) {
  if (!cc || cc.length !== 2) {
    return '';
  }
  const A = 0x1f1e6;
  return String.fromCodePoint(A + cc.toUpperCase().charCodeAt(0) - 65, A + cc.toUpperCase().charCodeAt(1) - 65) + ' ';
}

function fmtRate(bps) {
  if (!bps) {
    return '0 KB/s';
  }
  if (bps > 1024 * 1024) {
    return (bps / 1024 / 1024).toFixed(1) + ' MB/s';
  }
  return Math.round(bps / 1024) + ' KB/s';
}

function updateBar() {
  if (!bar) {
    return;
  }
  bar.backgroundColor = undefined;
  const md = new vscode.MarkdownString('', true);
  md.isTrusted = false;
  md.appendMarkdown('**PortableVPN**\n\n');
  if (engineProblem && !(engine && engine.isConnected)) {
    bar.text = '$(warning) VPN';
    bar.backgroundColor = new vscode.ThemeColor('statusBarItem.errorBackground');
    md.appendText(engineProblem);
  } else if (!status) {
    bar.text = '$(loading~spin) VPN';
    md.appendText(t('Starting…'));
  } else if (status.state === 'connected') {
    bar.text = `$(shield) ${serverLabel(status.server)}`;
    if (!status.healthy) {
      bar.backgroundColor = new vscode.ThemeColor('statusBarItem.warningBackground');
    }
    md.appendText(status.healthy ? t('Connected') : t('No answer from the server'));
    md.appendMarkdown('\n\n');
    md.appendText(`${flag(status.server && status.server.country)}${serverLabel(status.server)} — ${status.endpoint || ''}`);
    if (status.ip && status.ip.ip) {
      md.appendMarkdown('\n\n');
      md.appendText(t('Public IP: {0} {1}', status.ip.ip, status.ip.country || ''));
    }
    md.appendMarkdown('\n\n');
    md.appendText(`↓ ${fmtRate(status.rx_rate)}  ↑ ${fmtRate(status.tx_rate)}`);
  } else if (status.state === 'connecting') {
    bar.text = `$(sync~spin) ${serverLabel(status.server) || 'VPN'}`;
    if (status.reconnecting) {
      bar.backgroundColor = new vscode.ThemeColor('statusBarItem.warningBackground');
    }
    md.appendText(status.reconnecting ? t('Reconnecting…') : t('Connecting…'));
  } else {
    bar.text = cfg().get('killSwitch', false) ? '$(lock) VPN' : '$(circle-slash) VPN';
    md.appendText(t('Not connected'));
    if (cfg().get('killSwitch', false)) {
      md.appendMarkdown('\n\n');
      md.appendText(t('Kill switch: the editor is blocked until you connect.'));
    }
  }
  if (status && status.proxy_addr) {
    md.appendMarkdown('\n\n');
    md.appendText(t('Local proxy: {0}', status.proxy_addr));
  }
  md.appendMarkdown('\n\n');
  md.appendText(t('Click for the menu'));
  bar.tooltip = md;
}

async function showMenu() {
  const items = [];
  const on = isOn();
  if (on) {
    items.push({ label: '$(debug-disconnect) ' + t('Disconnect'), run: disconnect });
  } else if (servers.length) {
    items.push({ label: '$(plug) ' + t('Connect'), description: t('last server'), run: () => connect('') });
  }
  if (servers.length) {
    items.push({ label: t('Servers'), kind: vscode.QuickPickItemKind.Separator });
    const current = status && status.server ? status.server.id : '';
    for (const s of servers) {
      items.push({
        label: `${s.id === current && on ? '$(check)' : '$(server)'} ${flag(s.country)}${serverLabel(s)}`,
        description: serverDescription(s),
        run: () => connect(s.id),
      });
    }
    items.push({ label: '', kind: vscode.QuickPickItemKind.Separator });
  }
  items.push({ label: '$(add) ' + t('Import WireGuard .conf file…'), run: () => importFiles(true) });
  if (on && status.state === 'connected') {
    items.push({ label: '$(globe) ' + t('Check public IP address'), run: checkIp });
  }
  if (servers.length) {
    items.push({ label: '$(trash) ' + t('Delete a server…'), run: deleteServer });
  }
  if (isAntigravity() || on) {
    items.push({ label: '$(refresh) ' + t('Reload window (AI agent / language servers use the VPN)'), run: () => vscode.commands.executeCommand('workbench.action.reloadWindow') });
  }
  items.push({ label: '$(output) ' + t('Show log'), run: () => out.show() });
  items.push({ label: '$(gear) ' + t('Settings'), run: () => vscode.commands.executeCommand('portableVpn.settings') });
  const pick = await vscode.window.showQuickPick(items, { placeHolder: 'PortableVPN', matchOnDescription: true });
  if (pick && pick.run) {
    pick.run();
  }
}

function serverDescription(s) {
  const bits = [];
  if (s.free) {
    bits.push(t('Free'));
  }
  if (s.secure_core) {
    bits.push('Secure Core');
  }
  if (s.tor) {
    bits.push('Tor');
  }
  if (s.endpoint) {
    bits.push(s.endpoint);
  }
  return bits.join(' · ');
}

async function pickAndConnect() {
  if (!servers.length) {
    return connect('');
  }
  const pick = await vscode.window.showQuickPick(
    servers.map((s) => ({ label: `${flag(s.country)}${serverLabel(s)}`, description: serverDescription(s), id: s.id })),
    { placeHolder: t('Choose a server') },
  );
  if (pick) {
    await connect(pick.id);
  }
}

async function importFiles(offerConnect) {
  const uris = await vscode.window.showOpenDialog({
    canSelectMany: true,
    openLabel: t('Import'),
    filters: { 'WireGuard (.conf)': ['conf'] },
    title: t('Choose WireGuard .conf files (e.g. from account.protonvpn.com → Downloads)'),
  });
  if (!uris || !uris.length) {
    return [];
  }
  const entries = await importUris(uris);
  if (entries.length && offerConnect === true && !isOn()) {
    const label = t('Connect to {0}', serverLabel(entries[0]));
    const choice = await vscode.window.showInformationMessage(
      t('Imported {0} server(s).', String(entries.length)),
      label,
    );
    if (choice === label) {
      await connect(entries[0].id);
    }
  }
  return entries;
}

async function importUris(uris) {
  const entries = [];
  for (const uri of uris) {
    try {
      const stat = await vscode.workspace.fs.stat(uri);
      if (stat.size > MAX_CONF_SIZE) {
        throw new Error(t('the file is too large for a WireGuard configuration'));
      }
      const data = Buffer.from(await vscode.workspace.fs.readFile(uri)).toString('utf8');
      const entry = await engine.call('import', { name: path.basename(uri.path), data });
      entries.push(entry);
      out.info(`Imported ${entry.id}`);
    } catch (err) {
      vscode.window.showErrorMessage(t('{0}: {1}', path.basename(uri.path), err.message));
    }
  }
  return entries;
}

async function importAndConnect(uri, uris) {
  let list = Array.isArray(uris) && uris.length ? uris : uri ? [uri] : [];
  if (!list.length && vscode.window.activeTextEditor) {
    list = [vscode.window.activeTextEditor.document.uri];
  }
  if (!list.length) {
    return importFiles(true);
  }
  const entries = await importUris(list);
  if (entries.length) {
    await connect(entries[0].id);
  }
}

async function deleteServer() {
  if (!servers.length) {
    return;
  }
  const pick = await vscode.window.showQuickPick(
    servers.map((s) => ({ label: `${flag(s.country)}${serverLabel(s)}`, description: s.id, id: s.id })),
    { placeHolder: t('Delete which server?') },
  );
  if (!pick) {
    return;
  }
  const yes = t('Delete');
  const ok = await vscode.window.showWarningMessage(
    t('Delete {0}? The file is removed from PortableVPN (your downloaded copy is not touched).', pick.label),
    { modal: true },
    yes,
  );
  if (ok === yes) {
    try {
      await engine.call('delete', { server: pick.id });
    } catch (err) {
      vscode.window.showErrorMessage(err.message);
    }
  }
}

async function checkIp() {
  if (!status || status.state !== 'connected') {
    vscode.window.showInformationMessage(t('Not connected'));
    return;
  }
  try {
    await engine.call('checkip');
  } catch (err) {
    vscode.window.showErrorMessage(err.message);
    return;
  }
  await vscode.window.withProgress(
    { location: vscode.ProgressLocation.Notification, title: t('Checking the public IP address through the VPN…') },
    () =>
      new Promise((resolve) => {
        let seenChecking = false;
        const timer = setTimeout(finish, 35000);
        function onSt(st) {
          if (st.ip_state === 'checking') {
            seenChecking = true;
          } else if (seenChecking || st.ip_state === 'done') {
            finish();
          }
        }
        function finish() {
          clearTimeout(timer);
          engine.off('status', onSt);
          if (status && status.ip_state === 'done' && status.ip && status.ip.ip) {
            vscode.window.showInformationMessage(t('Public IP through the VPN: {0} {1}', status.ip.ip, status.ip.country || ''));
          } else {
            vscode.window.showWarningMessage(t('Could not determine the public IP address.'));
          }
          resolve();
        }
        engine.on('status', onSt);
      }),
  );
}

module.exports = { activate, deactivate };
