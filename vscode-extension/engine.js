'use strict';
// Starts / finds the shared portablevpn-engine and talks to it.
//
// One engine runs per user (all editor windows share it). Its address and a
// random token are in engine.json in the extension's global storage folder.
// Protocol: JSON lines over TCP on 127.0.0.1 (see cmd/portablevpn-engine).

const cp = require('child_process');
const fs = require('fs');
const net = require('net');
const path = require('path');
const { EventEmitter } = require('events');

const EXIT_PORT_BUSY = 3;
const EXIT_RUNNING = 4;

/** Path of the engine binary shipped inside the extension, or null. */
function engineBinary(extensionPath) {
  const exe = process.platform === 'win32' ? 'portablevpn-engine.exe' : 'portablevpn-engine';
  const p = path.join(extensionPath, 'bin', `${process.platform}-${process.arch}`, exe);
  return fs.existsSync(p) ? p : null;
}

function readInfo(dataDir) {
  try {
    const info = JSON.parse(fs.readFileSync(path.join(dataDir, 'engine.json'), 'utf8'));
    if (info && typeof info.control === 'string' && typeof info.token === 'string') {
      return info;
    }
  } catch (_) {
    // not running
  }
  return null;
}

function readStartError(dataDir) {
  try {
    const text = fs.readFileSync(path.join(dataDir, 'engine-error.txt'), 'utf8');
    const nl = text.indexOf('\n');
    return { code: parseInt(text.slice(0, nl), 10), message: text.slice(nl + 1).trim() };
  } catch (_) {
    return null;
  }
}

const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

class EngineError extends Error {
  constructor(code, message) {
    super(message);
    this.code = code;
  }
}

/**
 * Engine connection. Events: 'status' (status), 'servers' (list),
 * 'log' (lines), 'hello' (info), 'connected', 'disconnected'.
 */
class Engine extends EventEmitter {
  constructor({ binary, dataDir, port, log }) {
    super();
    this.binary = binary;
    this.dataDir = dataDir;
    this.port = port;
    this.log = log || (() => {});
    this.sock = null;
    this.buf = '';
    this.nextId = 1;
    this.pending = new Map();
    this.disposed = false;
    this.starting = null;
    this.hello = null;
  }

  get isConnected() {
    return !!this.sock && !!this.hello;
  }

  /** Connects to the running engine, starting one if needed. */
  ensure() {
    if (this.isConnected) {
      return Promise.resolve();
    }
    if (!this.starting) {
      this.starting = this._ensure().finally(() => {
        this.starting = null;
      });
    }
    return this.starting;
  }

  async _ensure() {
    fs.mkdirSync(this.dataDir, { recursive: true });
    const info = readInfo(this.dataDir);
    if (info && (await this._attach(info))) {
      return;
    }
    if (!this.binary) {
      throw new EngineError('nobinary', `no engine for ${process.platform}-${process.arch}`);
    }
    if (process.platform !== 'win32') {
      try {
        fs.chmodSync(this.binary, 0o755);
      } catch (_) {
        // read-only install: hope the bit is already set
      }
    }
    try {
      fs.unlinkSync(path.join(this.dataDir, 'engine-error.txt'));
    } catch (_) {
      // none
    }
    this.log(`Starting engine ${this.binary}`);
    let exitCode = null;
    const child = cp.spawn(this.binary, ['-data', this.dataDir, '-port', String(this.port), '-linger', '20s'], {
      detached: true, // must survive a window reload
      stdio: 'ignore',
      windowsHide: true,
      cwd: this.dataDir,
    });
    child.on('error', (err) => {
      exitCode = -1;
      this.log(`Engine could not start: ${err.message}`);
    });
    child.on('exit', (code) => {
      exitCode = code === null ? -1 : code;
    });
    child.unref();

    const deadline = Date.now() + 20000;
    while (Date.now() < deadline) {
      await sleep(150);
      const now = readInfo(this.dataDir);
      if (now && (await this._attach(now))) {
        return;
      }
      if (exitCode !== null) {
        if (exitCode === EXIT_RUNNING) {
          continue; // another window started it first: keep looking
        }
        const err = readStartError(this.dataDir);
        if (exitCode === EXIT_PORT_BUSY) {
          throw new EngineError('portbusy', err ? err.message : `port ${this.port} is in use`);
        }
        throw new EngineError('start', err ? err.message : `engine exited with code ${exitCode}`);
      }
    }
    throw new EngineError('timeout', 'the engine did not start in time');
  }

  /** Opens the control connection; resolves false if nothing answers. */
  _attach(info) {
    return new Promise((resolve) => {
      const [host, portStr] = splitHostPort(info.control);
      if (host !== '127.0.0.1') {
        resolve(false);
        return;
      }
      const sock = net.connect({ host, port: Number(portStr) });
      let settled = false;
      const done = (ok) => {
        if (!settled) {
          settled = true;
          clearTimeout(timer);
          resolve(ok);
        }
      };
      const timer = setTimeout(() => {
        sock.destroy();
        done(false);
      }, 4000);
      sock.setNoDelay(true);
      sock.on('error', () => done(false));
      sock.on('connect', () => {
        sock.write(JSON.stringify({ token: info.token }) + '\n');
      });
      this.buf = '';
      const onData = (chunk) => {
        this.buf += chunk.toString('utf8');
        let nl;
        while ((nl = this.buf.indexOf('\n')) >= 0) {
          const line = this.buf.slice(0, nl);
          this.buf = this.buf.slice(nl + 1);
          let msg;
          try {
            msg = JSON.parse(line);
          } catch (_) {
            continue;
          }
          if (!settled && msg.event === 'hello') {
            this.sock = sock;
            this.hello = msg;
            done(true);
            this.emit('hello', msg);
            this.emit('connected');
            continue;
          }
          this._dispatch(msg);
        }
      };
      sock.on('data', onData);
      sock.on('close', () => {
        done(false);
        if (this.sock === sock) {
          this.sock = null;
          this.hello = null;
          for (const p of this.pending.values()) {
            p.reject(new EngineError('closed', 'the engine connection was closed'));
          }
          this.pending.clear();
          if (!this.disposed) {
            this.emit('disconnected');
          }
        }
      });
    });
  }

  _dispatch(msg) {
    if (typeof msg.id === 'number' && this.pending.has(msg.id)) {
      const p = this.pending.get(msg.id);
      this.pending.delete(msg.id);
      if (msg.ok) {
        p.resolve(msg.result);
      } else {
        p.reject(new EngineError('engine', msg.error || 'failed'));
      }
      return;
    }
    if (msg.event === 'status') {
      this.emit('status', msg.status, msg.seq);
    } else if (msg.event === 'servers') {
      this.emit('servers', msg.servers || []);
    } else if (msg.event === 'log') {
      this.emit('log', msg.lines || []);
    }
  }

  /** Sends a command; resolves with its result. */
  async call(cmd, fields) {
    await this.ensure();
    return this.callNow(cmd, fields);
  }

  /** Like call, but never starts the engine. */
  callNow(cmd, fields, timeoutMs = 30000) {
    if (!this.sock) {
      return Promise.reject(new EngineError('closed', 'not connected to the engine'));
    }
    const id = this.nextId++;
    const msg = Object.assign({ id, cmd }, fields || {});
    return new Promise((resolve, reject) => {
      const timer = setTimeout(() => {
        if (this.pending.has(id)) {
          this.pending.delete(id);
          reject(new EngineError('timeout', `${cmd}: no answer from the engine`));
        }
      }, timeoutMs);
      this.pending.set(id, {
        resolve: (v) => {
          clearTimeout(timer);
          resolve(v);
        },
        reject: (e) => {
          clearTimeout(timer);
          reject(e);
        },
      });
      this.sock.write(JSON.stringify(msg) + '\n');
    });
  }

  dispose() {
    this.disposed = true;
    if (this.sock) {
      this.sock.destroy();
      this.sock = null;
    }
  }
}

function splitHostPort(s) {
  const i = s.lastIndexOf(':');
  return [s.slice(0, i).replace(/^\[|\]$/g, ''), s.slice(i + 1)];
}

module.exports = { Engine, EngineError, engineBinary, readInfo };
