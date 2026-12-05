'use strict';
// End-to-end test of the extension without an editor: a small fake of the
// `vscode` API, the real engine (bin/<platform>-<arch>) and a local
// user-space WireGuard server (tools/testserver).
//
//   go build -o vscode-extension/bin/linux-x64/portablevpn-engine ./cmd/portablevpn-engine
//   node vscode-extension/test/run.js
//
// Needs Go (to build the test server) and curl.

const assert = require('assert');
const cp = require('child_process');
const fs = require('fs');
const http = require('http');
const net = require('net');
const os = require('os');
const path = require('path');
const Module = require('module');
const { EventEmitter } = require('events');

const extDir = path.resolve(__dirname, '..');
const repo = path.resolve(extDir, '..');
const tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'pvpn-ext-'));

// ------------------------------------------------------------ fake vscode

const settings = new Map(); // "section.key" -> global value
const configEvents = new EventEmitter();
const messages = [];
const answers = []; // scripted answers for show*Message, in order
const commands = new Map();
let quickPickAnswer = null;

function format(s, args) {
  return s.replace(/\{(\d+)\}/g, (_, i) => String(args[i]));
}

class Uri {
  constructor(p) {
    this.fsPath = p;
    this.path = p;
  }
  static file(p) {
    return new Uri(p);
  }
}

const vscode = {
  Uri,
  l10n: { t: (s, ...args) => format(s, args) },
  env: { appName: 'Antigravity', uriScheme: 'antigravity' },
  StatusBarAlignment: { Left: 1, Right: 2 },
  QuickPickItemKind: { Separator: -1, Default: 0 },
  ConfigurationTarget: { Global: 1 },
  ProgressLocation: { Notification: 15 },
  ThemeColor: class {
    constructor(id) {
      this.id = id;
    }
  },
  MarkdownString: class {
    constructor(v) {
      this.value = v || '';
    }
    appendMarkdown(s) {
      this.value += s;
    }
    appendText(s) {
      this.value += s;
    }
  },
  window: {
    activeTextEditor: undefined,
    createOutputChannel: () => {
      const log = (lvl) => (m) => process.env.VERBOSE && console.log(`  [${lvl}] ${m}`);
      return { info: log('info'), warn: log('warn'), error: log('error'), show() {}, dispose() {} };
    },
    createStatusBarItem: () => ({ show() {}, dispose() {}, text: '' }),
    showInformationMessage: (m) => record('info', m),
    showWarningMessage: (m) => record('warn', m),
    showErrorMessage: (m) => record('error', m),
    showQuickPick: async () => quickPickAnswer,
    showOpenDialog: async () => undefined,
    withProgress: (_o, fn) => fn(),
  },
  workspace: {
    getConfiguration(section) {
      const key = (k) => `${section}.${k}`;
      return {
        get: (k, def) => (settings.has(key(k)) ? settings.get(key(k)) : def),
        inspect: (k) => ({ globalValue: settings.get(key(k)) }),
        update: async (k, v) => {
          if (v === undefined) {
            settings.delete(key(k));
          } else {
            settings.set(key(k), v);
          }
          configEvents.emit('change', { affectsConfiguration: (s) => key(k).startsWith(s) });
        },
      };
    },
    onDidChangeConfiguration: (fn) => {
      // (disposed with the extension's subscriptions)
      configEvents.on('change', fn);
      return { dispose: () => configEvents.off('change', fn) };
    },
    fs: {
      stat: async (u) => ({ size: fs.statSync(u.fsPath).size }),
      readFile: async (u) => fs.readFileSync(u.fsPath),
    },
  },
  commands: {
    registerCommand: (id, fn) => {
      commands.set(id, fn);
      return { dispose: () => commands.delete(id) };
    },
    executeCommand: async (id, ...args) => {
      if (commands.has(id)) {
        return commands.get(id)(...args);
      }
      messages.push({ kind: 'command', text: id });
      return undefined;
    },
  },
};

async function record(kind, text) {
  messages.push({ kind, text });
  if (process.env.VERBOSE) {
    console.log(`  (${kind}) ${text}`);
  }
  return answers.shift();
}

const origResolve = Module._resolveFilename;
Module._resolveFilename = function (request, ...rest) {
  if (request === 'vscode') {
    return 'vscode';
  }
  return origResolve.call(this, request, ...rest);
};
require.cache.vscode = { id: 'vscode', filename: 'vscode', loaded: true, exports: vscode };

function freshExtension() {
  for (const k of Object.keys(require.cache)) {
    if (k.startsWith(extDir) && !k.includes(`${path.sep}test${path.sep}`)) {
      delete require.cache[k];
    }
  }
  return require(path.join(extDir, 'extension.js'));
}

const globalState = new Map();
function makeContext() {
  const envColl = new Map();
  return {
    extensionPath: extDir,
    globalStorageUri: { fsPath: path.join(tmp, 'storage') },
    subscriptions: [],
    globalState: {
      get: (k, d) => (globalState.has(k) ? globalState.get(k) : d),
      update: async (k, v) => (v === undefined ? globalState.delete(k) : globalState.set(k, v)),
    },
    environmentVariableCollection: {
      persistent: true,
      description: '',
      replace: (k, v) => envColl.set(k, v),
      append: (k, v) => envColl.set(k, (process.env[k] || '') + v),
      clear: () => envColl.clear(),
      map: envColl,
    },
  };
}

// ----------------------------------------------------------------- helpers

const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

async function waitFor(what, cond, ms = 25000) {
  const end = Date.now() + ms;
  while (Date.now() < end) {
    if (await cond()) {
      return;
    }
    await sleep(50);
  }
  throw new Error(`timed out waiting for ${what}`);
}

function freePort() {
  return new Promise((resolve) => {
    const s = net.createServer().listen(0, '127.0.0.1', () => {
      const p = s.address().port;
      s.close(() => resolve(p));
    });
  });
}

function getViaProxy(proxyPort, url) {
  return new Promise((resolve, reject) => {
    const req = http.get({ host: '127.0.0.1', port: proxyPort, path: url, headers: { Host: new URL(url).host }, timeout: 15000 }, (res) => {
      let body = '';
      res.on('data', (d) => (body += d));
      res.on('end', () => resolve({ status: res.statusCode, body }));
    });
    req.on('error', reject);
    req.on('timeout', () => req.destroy(new Error('timeout')));
  });
}

function curlWithEnv(url) {
  // A child process started by the editor, like Antigravity's agent: it only
  // sees the proxy through the inherited environment.
  const r = cp.spawnSync('curl', ['-s', '--max-time', '15', url], { env: process.env, encoding: 'utf8' });
  return r.stdout;
}

// -------------------------------------------------------------------- test

// Like the editor: deactivate, then dispose what the extension registered.
async function closeWindow(ext, context) {
  await ext.deactivate();
  for (const d of context.subscriptions) {
    d.dispose();
  }
}

async function main() {
  const plat = `${process.platform}-${process.arch}`;
  const bin = path.join(extDir, 'bin', plat, process.platform === 'win32' ? 'portablevpn-engine.exe' : 'portablevpn-engine');
  assert.ok(fs.existsSync(bin), `build the engine first: ${bin}`);

  // Local WireGuard server.
  const wgPort = 40000 + Math.floor(Math.random() * 20000);
  const confPath = path.join(tmp, 'NL-FREE#7.conf');
  // Built first: "go run" would leave the server running after the test.
  const serverBin = path.join(tmp, process.platform === 'win32' ? 'testserver.exe' : 'testserver');
  cp.execFileSync('go', ['build', '-o', serverBin, './tools/testserver'], { cwd: repo, stdio: 'inherit' });
  const server = cp.spawn(serverBin, ['-port', String(wgPort), '-out', confPath, '-name', 'NL-FREE#7'], {
    cwd: repo,
    stdio: process.env.VERBOSE ? 'inherit' : 'ignore',
  });
  process.on('exit', () => server.kill('SIGKILL'));
  await waitFor('test server', () => fs.existsSync(confPath), 120000);
  await sleep(300);

  const proxyPort = await freePort();
  settings.set('portableVpn.proxyPort', proxyPort);
  settings.set('http.proxy', 'http://corp-proxy:8080'); // the user's own setting
  const url = `http://127.0.0.1:${proxyPort}`;
  delete process.env.HTTPS_PROXY;
  delete process.env.HTTP_PROXY;
  delete process.env.http_proxy;
  delete process.env.https_proxy;

  // 1. First start: nothing imported, VPN off.
  let ext = freshExtension();
  let context = makeContext();
  ext.activate(context);
  assert.strictEqual(process.env.HTTPS_PROXY, undefined, 'no proxy variables before the VPN was ever used');
  const storage = context.globalStorageUri.fsPath;
  await waitFor('engine', () => fs.existsSync(path.join(storage, 'engine.json')));
  console.log('ok  engine started');

  // 2. Import and connect from the explorer context menu.
  answers.push(undefined); // the "reload window" question: ignore
  await commands.get('portableVpn.importAndConnect')(Uri.file(confPath), [Uri.file(confPath)]);
  assert.strictEqual(settings.get('http.proxy'), url, 'http.proxy points at the VPN');
  assert.strictEqual(process.env.HTTPS_PROXY, url, 'child processes get HTTPS_PROXY');
  assert.ok(process.env.NO_PROXY.includes('127.0.0.1'));
  assert.strictEqual(context.environmentVariableCollection.map.get('HTTPS_PROXY'), url, 'terminals get HTTPS_PROXY');
  await waitFor('connected', () => messages.some((m) => /Antigravity's AI agent/.test(m.text)));
  console.log('ok  imported, connected, editor + processes + terminals pointed at the VPN');
  console.log('ok  Antigravity was asked to reload (its agent started before the VPN)');

  let r = await getViaProxy(proxyPort, 'http://test.example/');
  assert.strictEqual(r.body, 'hello from inside the tunnel');
  assert.strictEqual(curlWithEnv('http://test.example/'), 'hello from inside the tunnel');
  console.log('ok  traffic of the editor and of child processes goes through the tunnel');

  // 3. Window reload: the VPN stays up, the new window has the proxy in its
  // environment from the very start (so Antigravity's agent inherits it).
  await closeWindow(ext, context);
  assert.strictEqual(settings.get('http.proxy'), 'http://corp-proxy:8080', 'last window closing restores http.proxy');
  delete process.env.HTTPS_PROXY;
  messages.length = 0;
  ext = freshExtension();
  context = makeContext();
  ext.activate(context);
  assert.strictEqual(process.env.HTTPS_PROXY, url, 'proxy variables are set synchronously during activation');
  await waitFor('http.proxy re-applied', () => settings.get('http.proxy') === url);
  await sleep(1500);
  assert.ok(!messages.some((m) => /Antigravity's AI agent/.test(m.text)), 'no reload question after a reload');
  r = await getViaProxy(proxyPort, 'http://test.example/');
  assert.strictEqual(r.body, 'hello from inside the tunnel');
  console.log('ok  window reload keeps the VPN and gives the agent the proxy from the start');

  // 4. Disconnect: the editor setting is restored; programs that still use
  // the proxy go out directly (test.example only exists in the tunnel).
  await commands.get('portableVpn.disconnect')();
  assert.strictEqual(settings.get('http.proxy'), 'http://corp-proxy:8080');
  assert.strictEqual(context.environmentVariableCollection.map.size, 0);
  r = await getViaProxy(proxyPort, 'http://test.example/');
  assert.notStrictEqual(r.status, 503, 'direct mode while off');
  assert.notStrictEqual(r.body, 'hello from inside the tunnel');
  console.log('ok  disconnect restores http.proxy and terminals; old programs go direct');

  // 5. Kill switch: blocked while off, and the editor stays pointed at it.
  await vscode.workspace.getConfiguration('portableVpn').update('killSwitch', true);
  await waitFor('kill switch', async () => (await getViaProxy(proxyPort, 'http://test.example/')).status === 503);
  await waitFor('editor blocked', () => settings.get('http.proxy') === url);
  console.log('ok  kill switch blocks the editor while the VPN is off');
  await vscode.workspace.getConfiguration('portableVpn').update('killSwitch', false);
  await waitFor('kill switch off', () => settings.get('http.proxy') === 'http://corp-proxy:8080');

  // 6. Connect from the menu, then the engine dies: it is restarted and the
  // VPN comes back by itself.
  // (the menu's server list, picking the imported server)
  quickPickAnswer = { label: 'NL-FREE#7', id: 'NL-FREE-7.conf' };
  await commands.get('portableVpn.connect')();
  await waitFor('connected again', async () => (await getViaProxy(proxyPort, 'http://test.example/')).body === 'hello from inside the tunnel');
  const info = JSON.parse(fs.readFileSync(path.join(storage, 'engine.json'), 'utf8'));
  process.kill(info.pid, 'SIGKILL');
  await waitFor('engine restarted and reconnected', async () => {
    try {
      return (await getViaProxy(proxyPort, 'http://test.example/')).body === 'hello from inside the tunnel';
    } catch (_) {
      return false;
    }
  }, 40000);
  console.log('ok  a crashed engine is restarted and reconnects');

  // 7. Bad file.
  const bad = path.join(tmp, 'bad.conf');
  fs.writeFileSync(bad, 'not a config');
  messages.length = 0;
  await commands.get('portableVpn.importAndConnect')(Uri.file(bad));
  assert.ok(messages.some((m) => m.kind === 'error' && m.text.startsWith('bad.conf:')));
  console.log('ok  invalid files are refused with a message');

  // Clean up: switch off, close the window, stop the engine.
  await commands.get('portableVpn.disconnect')();
  await closeWindow(ext, context);
  const now = JSON.parse(fs.readFileSync(path.join(storage, 'engine.json'), 'utf8'));
  process.kill(now.pid, 'SIGTERM');
  assert.strictEqual(settings.get('http.proxy'), 'http://corp-proxy:8080');
  console.log('\nall extension tests passed');
}

main()
  .then(() => process.exit(0))
  .catch((err) => {
    console.error('FAIL', err);
    try {
      const info = JSON.parse(fs.readFileSync(path.join(tmp, 'storage', 'engine.json'), 'utf8'));
      process.kill(info.pid, 'SIGTERM');
    } catch (_) {
      // not running
    }
    process.exit(1);
  });
