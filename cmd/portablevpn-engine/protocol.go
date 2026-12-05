package main

// Control protocol (JSON, one object per line, over TCP on 127.0.0.1):
//
//	client → {"token":"…"}                      first line, from engine.json
//	engine → {"event":"hello","version":"…","proxy":"127.0.0.1:1090"}
//	client → {"id":1,"cmd":"connect","server":"NL-FREE-1.conf"}
//	engine → {"id":1,"ok":true}  or  {"id":1,"ok":false,"error":"…"}
//	engine → {"event":"status","seq":7,"status":{…}}  whenever something changes;
//	         a status with a lower seq than one already seen is older: ignore it
//	engine → {"event":"servers","servers":[…]}  after import / delete
//	engine → {"event":"log","lines":[…]}        new log lines
//
// Commands: status, servers, logs {since}, import {name, data},
// delete {server}, connect {server}, disconnect, checkip,
// settings {kill_switch, keep_running, port_mode, mtu, keepalive,
// auto_reconnect, debug}, release (the window is closing: the reply says
// how many other windows remain), stop.

import (
	"bufio"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ahmedalgarbani/portable-vpn/internal/core"
	"github.com/ahmedalgarbani/portable-vpn/internal/proxy"
)

type engineInfo struct {
	PID     int    `json:"pid"`
	Control string `json:"control"`
	Token   string `json:"token"`
	Proxy   string `json:"proxy"`
	Version string `json:"version"`
}

func readInfo(path string) (engineInfo, bool) {
	var info engineInfo
	data, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(data, &info) != nil || info.Control == "" || info.Token == "" {
		return info, false
	}
	return info, true
}

// pingEngine reports whether an engine answers at the address in info.
func pingEngine(info engineInfo) bool {
	c, err := net.DialTimeout("tcp", info.Control, 2*time.Second)
	if err != nil {
		return false
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(3 * time.Second))
	if err := json.NewEncoder(c).Encode(map[string]string{"token": info.Token}); err != nil {
		return false
	}
	var hello struct {
		Event string `json:"event"`
	}
	line, err := bufio.NewReader(c).ReadBytes('\n')
	return err == nil && json.Unmarshal(line, &hello) == nil && hello.Event == "hello"
}

type engine struct {
	m        *core.Manager
	ln       net.Listener
	token    string
	infoPath string
	linger   time.Duration

	mu          sync.Mutex
	clients     map[*client]struct{}
	lastClient  time.Time // when the number of clients last dropped to zero
	keepRunning bool
	killSwitch  bool
	stopped     bool
	done        chan struct{}

	statusSeq atomic.Uint64
}

// statusEvent takes a numbered snapshot. The number is taken first, so a
// higher number never describes an older state than a lower one.
func (e *engine) statusEvent() map[string]any {
	seq := e.statusSeq.Add(1)
	return map[string]any{"event": "status", "seq": seq, "status": e.m.Status()}
}

type client struct {
	conn net.Conn
	mu   sync.Mutex // serialises writes
	enc  *json.Encoder
}

func (c *client) send(v any) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	if c.enc.Encode(v) != nil {
		c.conn.Close()
	}
}

func newEngine(m *core.Manager, infoPath string, linger time.Duration) (*engine, error) {
	tok := make([]byte, 24)
	if _, err := rand.Read(tok); err != nil {
		return nil, err
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	e := &engine{
		m:          m,
		ln:         ln,
		token:      hex.EncodeToString(tok),
		infoPath:   infoPath,
		linger:     linger,
		clients:    map[*client]struct{}{},
		lastClient: time.Now(),
		done:       make(chan struct{}),
	}
	// Until the extension says otherwise: when the user switches the VPN
	// off, programs pointed at the proxy go out directly.
	m.SetIdleBackend(proxy.Direct{})
	info := engineInfo{PID: os.Getpid(), Control: ln.Addr().String(), Token: e.token, Proxy: m.ProxyAddr(), Version: version}
	data, _ := json.Marshal(info)
	tmp := infoPath + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		ln.Close()
		return nil, err
	}
	if err := os.Rename(tmp, infoPath); err != nil {
		ln.Close()
		return nil, err
	}
	return e, nil
}

func (e *engine) serve() {
	go e.broadcastLoop()
	go e.lifetimeLoop()
	for {
		c, err := e.ln.Accept()
		if err != nil {
			select {
			case <-e.done:
				return
			default:
			}
			var ne net.Error
			if errors.As(err, &ne) && ne.Timeout() {
				continue
			}
			time.Sleep(50 * time.Millisecond)
			continue
		}
		go e.handle(c)
	}
}

func (e *engine) stop(why string) {
	e.mu.Lock()
	if e.stopped {
		e.mu.Unlock()
		return
	}
	e.stopped = true
	clients := e.clients
	e.clients = map[*client]struct{}{}
	e.mu.Unlock()
	e.m.Log().Infof("Engine stopping (%s)", why)
	// Only remove engine.json if it is still ours.
	if info, ok := readInfo(e.infoPath); ok && info.Token == e.token {
		os.Remove(e.infoPath)
	}
	close(e.done)
	e.ln.Close()
	for c := range clients {
		c.conn.Close()
	}
	e.m.Shutdown()
}

// lifetimeLoop stops the engine once no editor window has been connected
// for the linger time (unless the VPN should keep running without them).
func (e *engine) lifetimeLoop() {
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		select {
		case <-e.done:
			return
		case <-tick.C:
		}
		e.mu.Lock()
		idle := len(e.clients) == 0 && time.Since(e.lastClient) > e.linger
		keep := e.keepRunning
		e.mu.Unlock()
		if idle && (!keep || e.m.Status().State == core.StateDisconnected) {
			e.stop("no editor window left")
			return
		}
	}
}

// broadcastLoop sends status and log updates to every window, at most a
// few times per second.
func (e *engine) broadcastLoop() {
	ch, unsub := e.m.Subscribe()
	defer unsub()
	lastSeq := 0
	if lines := e.m.Log().Since(0); len(lines) > 0 {
		lastSeq = lines[len(lines)-1].Seq
	}
	tick := time.NewTicker(time.Second) // live rates while connected
	defer tick.Stop()
	for {
		select {
		case <-e.done:
			return
		case <-ch:
		case <-tick.C:
		}
		time.Sleep(150 * time.Millisecond) // coalesce bursts
		select {
		case <-ch:
		default:
		}
		e.broadcast(e.statusEvent())
		if lines := e.m.Log().Since(lastSeq); len(lines) > 0 {
			lastSeq = lines[len(lines)-1].Seq
			e.broadcast(map[string]any{"event": "log", "lines": lines})
		}
	}
}

func (e *engine) broadcast(v any) {
	e.mu.Lock()
	list := make([]*client, 0, len(e.clients))
	for c := range e.clients {
		list = append(list, c)
	}
	e.mu.Unlock()
	for _, c := range list {
		c.send(v)
	}
}

type request struct {
	ID     int             `json:"id"`
	Cmd    string          `json:"cmd"`
	Server string          `json:"server,omitempty"`
	Name   string          `json:"name,omitempty"`
	Data   string          `json:"data,omitempty"`
	Since  int             `json:"since,omitempty"`
	Set    json.RawMessage `json:"settings,omitempty"`
}

type engineSettings struct {
	KillSwitch    *bool   `json:"kill_switch"`
	KeepRunning   *bool   `json:"keep_running"`
	PortMode      *string `json:"port_mode"`
	MTU           *int    `json:"mtu"`
	Keepalive     *int    `json:"keepalive"`
	AutoReconnect *bool   `json:"auto_reconnect"`
	Debug         *bool   `json:"debug"`
}

const maxLine = 256 << 10 // a .conf file is at most 64 KiB

func (e *engine) handle(conn net.Conn) {
	defer conn.Close()
	r := bufio.NewReaderSize(conn, 4096)
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	line, err := readLine(r)
	if err != nil {
		return
	}
	var auth struct {
		Token string `json:"token"`
	}
	if json.Unmarshal(line, &auth) != nil || subtle.ConstantTimeCompare([]byte(auth.Token), []byte(e.token)) != 1 {
		return
	}
	conn.SetReadDeadline(time.Time{})

	c := &client{conn: conn, enc: json.NewEncoder(conn)}
	e.mu.Lock()
	if e.stopped {
		e.mu.Unlock()
		return
	}
	e.clients[c] = struct{}{}
	e.mu.Unlock()
	defer func() {
		e.mu.Lock()
		if _, ok := e.clients[c]; ok {
			delete(e.clients, c)
			if len(e.clients) == 0 {
				e.lastClient = time.Now()
			}
		}
		e.mu.Unlock()
	}()

	c.send(map[string]any{"event": "hello", "version": version, "proxy": e.m.ProxyAddr(), "pid": os.Getpid()})
	c.send(e.statusEvent())
	c.send(map[string]any{"event": "servers", "servers": e.m.Servers()})

	for {
		line, err := readLine(r)
		if err != nil {
			return
		}
		var req request
		if err := json.Unmarshal(line, &req); err != nil {
			c.send(map[string]any{"ok": false, "error": "bad request"})
			continue
		}
		result, err := e.do(c, req)
		switch req.Cmd {
		case "connect", "disconnect", "settings", "delete":
			// The new state reaches the window before the reply does.
			c.send(e.statusEvent())
		}
		resp := map[string]any{"id": req.ID, "ok": err == nil}
		if err != nil {
			resp["error"] = err.Error()
		} else if result != nil {
			resp["result"] = result
		}
		c.send(resp)
		if req.Cmd == "stop" && err == nil {
			go e.stop("stopped by the editor")
			return
		}
	}
}

func readLine(r *bufio.Reader) ([]byte, error) {
	var buf []byte
	for {
		part, isPrefix, err := r.ReadLine()
		if err != nil {
			return nil, err
		}
		buf = append(buf, part...)
		if len(buf) > maxLine {
			return nil, errors.New("line too long")
		}
		if !isPrefix {
			return buf, nil
		}
	}
}

func (e *engine) do(c *client, req request) (any, error) {
	m := e.m
	switch req.Cmd {
	case "status":
		return m.Status(), nil
	case "servers":
		return m.Servers(), nil
	case "logs":
		return m.Log().Since(req.Since), nil
	case "import":
		if req.Data == "" {
			return nil, errors.New("empty file")
		}
		entry, err := m.Import(req.Name, []byte(req.Data))
		if err != nil {
			return nil, err
		}
		e.broadcast(map[string]any{"event": "servers", "servers": m.Servers()})
		return entry, nil
	case "delete":
		if err := m.Delete(req.Server); err != nil {
			return nil, err
		}
		e.broadcast(map[string]any{"event": "servers", "servers": m.Servers()})
		return nil, nil
	case "connect":
		return nil, m.Connect(req.Server)
	case "disconnect":
		m.Disconnect()
		return nil, nil
	case "checkip":
		go m.CheckIP()
		return nil, nil
	case "settings":
		return nil, e.applySettings(req.Set)
	case "release":
		e.mu.Lock()
		delete(e.clients, c)
		others := len(e.clients)
		if others == 0 {
			e.lastClient = time.Now()
		}
		e.mu.Unlock()
		return map[string]int{"others": others}, nil
	case "stop":
		return nil, nil
	}
	return nil, fmt.Errorf("unknown command %q", req.Cmd)
}

func (e *engine) applySettings(raw json.RawMessage) error {
	var in engineSettings
	if len(raw) == 0 || json.Unmarshal(raw, &in) != nil {
		return errors.New("bad settings")
	}
	s := e.m.Settings()
	if in.PortMode != nil {
		s.PortMode = *in.PortMode
	}
	if in.MTU != nil {
		s.MTU = *in.MTU
	}
	if in.Keepalive != nil {
		s.Keepalive = *in.Keepalive
	}
	if in.AutoReconnect != nil {
		s.AutoReconnect = *in.AutoReconnect
	}
	if in.Debug != nil {
		s.Debug = *in.Debug
	}
	if err := e.m.UpdateSettings(s); err != nil {
		return err
	}
	e.mu.Lock()
	if in.KeepRunning != nil {
		e.keepRunning = *in.KeepRunning
	}
	changed := in.KillSwitch != nil && *in.KillSwitch != e.killSwitch
	if in.KillSwitch != nil {
		e.killSwitch = *in.KillSwitch
	}
	kill := e.killSwitch
	e.mu.Unlock()
	if changed {
		if kill {
			e.m.SetIdleBackend(nil)
		} else {
			e.m.SetIdleBackend(proxy.Direct{})
		}
	}
	return nil
}
