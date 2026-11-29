// Package web serves the dashboard (an embedded single page app) and its
// JSON API on 127.0.0.1.
//
// Protection against other websites: every API call needs a random token
// that is only embedded in the page served to the dashboard, the Host header
// must be the loopback address (defeats DNS rebinding) and cross-origin
// requests are rejected.
package web

import (
	"bytes"
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"net"
	"net/http"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/ahmedalgarbani/portable-vpn/internal/core"
)

//go:embed ui
var uiFiles embed.FS

// AppID identifies this program on /api/ping (used by a second instance to
// find the first one).
const AppID = "PortableVPN"

// Hooks are platform actions the API can trigger.
type Hooks struct {
	Quit       func()
	OpenFolder func(path string) error
}

// Server is the dashboard server.
type Server struct {
	m      *core.Manager
	hooks  Hooks
	token  string // required in the X-PVPN-Token header of API calls
	key    string // required in the dashboard URL (?k=...)
	ln     net.Listener
	srv    *http.Server
	port   int
	assets fs.FS
}

// Listen starts the dashboard on 127.0.0.1:port, or on a random port when
// that one is taken.
func Listen(m *core.Manager, port int, hooks Hooks) (*Server, error) {
	// Try a few fixed ports first: the browser extension finds the
	// dashboard API there even when the first port is taken.
	var ln net.Listener
	var err error
	for i := 0; i < 10 && port > 0 && port+i <= 65535; i++ {
		if ln, err = net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port+i))); err == nil {
			break
		}
	}
	if ln == nil {
		ln, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return nil, err
		}
	}
	tok := make([]byte, 24)
	key := make([]byte, 16)
	if _, err := rand.Read(tok); err != nil {
		ln.Close()
		return nil, err
	}
	if _, err := rand.Read(key); err != nil {
		ln.Close()
		return nil, err
	}
	assets, _ := fs.Sub(uiFiles, "ui")
	s := &Server{
		m:      m,
		hooks:  hooks,
		token:  hex.EncodeToString(tok),
		key:    hex.EncodeToString(key),
		ln:     ln,
		port:   ln.Addr().(*net.TCPAddr).Port,
		assets: assets,
	}
	s.srv = &http.Server{
		Handler:           s.routes(),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
	go s.srv.Serve(ln)
	return s, nil
}

// URL is the dashboard address. It contains a random key, so other users
// of the same computer cannot open the dashboard.
func (s *Server) URL() string { return fmt.Sprintf("http://127.0.0.1:%d/?k=%s", s.port, s.key) }

// Port is the dashboard port.
func (s *Server) Port() int { return s.port }

// Close stops the server.
func (s *Server) Close() error { return s.srv.Close() }

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.index)
	mux.HandleFunc("GET /assets/{file}", s.asset)
	mux.HandleFunc("GET /api/ping", s.ping)
	api := func(pattern string, h func(http.ResponseWriter, *http.Request)) {
		mux.HandleFunc(pattern, s.requireToken(h))
	}
	api("GET /api/status", s.status)
	api("GET /api/servers", s.servers)
	api("POST /api/servers", s.importServer)
	api("DELETE /api/servers/{id}", s.deleteServer)
	api("POST /api/connect", s.connect)
	api("POST /api/disconnect", s.disconnect)
	api("POST /api/check-ip", s.checkIP)
	api("GET /api/settings", s.getSettings)
	api("PUT /api/settings", s.putSettings)
	api("GET /api/logs", s.logs)
	api("POST /api/open-folder", s.openFolder)
	api("POST /api/quit", s.quit)
	api("GET /api/extension", s.extensionCode)
	api("POST /api/extension/reset", s.extensionReset)

	// API for the paired browser extension (see extension/).
	ext := func(pattern string, h func(http.ResponseWriter, *http.Request)) {
		mux.HandleFunc(pattern, s.requireExtToken(h))
	}
	ext("GET /api/ext/ping", s.ping)
	ext("GET /api/ext/status", s.extStatus)
	ext("GET /api/ext/servers", s.extServers)
	ext("POST /api/ext/connect", s.extConnect)
	ext("POST /api/ext/disconnect", s.extDisconnect)
	ext("POST /api/ext/check-ip", s.checkIP)
	ext("GET /api/ext/dashboard", s.extDashboard)
	return s.guard(mux)
}

// guard rejects requests whose Host is not our loopback address.
func (s *Server) guard(next http.Handler) http.Handler {
	allowed := map[string]bool{
		fmt.Sprintf("127.0.0.1:%d", s.port): true,
		fmt.Sprintf("localhost:%d", s.port): true,
		fmt.Sprintf("[::1]:%d", s.port):     true,
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		if !allowed[strings.ToLower(r.Host)] {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		o := r.Header.Get("Origin")
		if strings.HasPrefix(r.URL.Path, "/api/ext/") && isExtensionOrigin(o) {
			// Browser extensions call from their own origin; the extension
			// token (checked by requireExtToken) is what authorises them.
			h.Set("Access-Control-Allow-Origin", o)
			h.Set("Access-Control-Allow-Headers", "X-PVPN-Ext-Token, Content-Type")
			h.Set("Access-Control-Allow-Methods", "GET, POST")
			h.Set("Access-Control-Max-Age", "600")
			h.Set("Vary", "Origin")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
			return
		}
		if o != "" && o != "null" {
			if !allowed[strings.TrimPrefix(strings.TrimPrefix(strings.ToLower(o), "http://"), "https://")] ||
				!strings.HasPrefix(strings.ToLower(o), "http://") {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func isExtensionOrigin(o string) bool {
	o = strings.ToLower(o)
	return strings.HasPrefix(o, "chrome-extension://") || strings.HasPrefix(o, "moz-extension://")
}

func (s *Server) requireExtToken(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.m.CheckExtensionToken(r.Header.Get("X-PVPN-Ext-Token")) {
			writeError(w, http.StatusForbidden, "bad_ext_token", "the browser extension is not paired (or the code was renewed)")
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		h(w, r)
	}
}

// pairingCode is what the user copies into the extension: the dashboard
// port and the secret.
func (s *Server) pairingCode(tok string) string {
	return fmt.Sprintf("pvpn:%d:%s", s.port, tok)
}

func (s *Server) extensionCode(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"code": s.pairingCode(s.m.ExtensionToken())})
}

func (s *Server) extensionReset(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"code": s.pairingCode(s.m.ResetExtensionToken())})
}

// extStatus is the subset of the status the extension needs.
type extStatus struct {
	State        core.State  `json:"state"`
	Reconnecting bool        `json:"reconnecting"`
	Healthy      bool        `json:"healthy"`
	ErrorCode    string      `json:"error_code,omitempty"`
	Error        string      `json:"error,omitempty"`
	Server       *extServer  `json:"server,omitempty"`
	ProxyAddr    string      `json:"proxy_addr,omitempty"`
	RxRate       float64     `json:"rx_rate"`
	TxRate       float64     `json:"tx_rate"`
	IPState      string      `json:"ip_state"`
	IP           core.IPInfo `json:"ip"`
	Version      string      `json:"version"`
	Servers      int         `json:"servers"`
}

type extServer struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Country      string `json:"country,omitempty"`
	EntryCountry string `json:"entry_country,omitempty"`
	Free         bool   `json:"free"`
	SecureCore   bool   `json:"secure_core"`
	Tor          bool   `json:"tor"`
}

func toExtServer(e *core.ServerEntry) *extServer {
	if e == nil {
		return nil
	}
	return &extServer{ID: e.ID, Name: e.Name, Country: e.Country, EntryCountry: e.EntryCountry,
		Free: e.Free, SecureCore: e.SecureCore, Tor: e.Tor}
}

func (s *Server) extStatus(w http.ResponseWriter, r *http.Request) {
	st := s.m.Status()
	n := 0
	for _, e := range s.m.Servers() {
		if e.Kind == "wireguard" {
			n++
		}
	}
	writeJSON(w, http.StatusOK, extStatus{
		State: st.State, Reconnecting: st.Reconnecting, Healthy: st.Healthy,
		ErrorCode: st.ErrorCode, Error: st.Error, Server: toExtServer(st.Server),
		ProxyAddr: st.ProxyAddr, RxRate: st.RxRate, TxRate: st.TxRate,
		IPState: st.IPState, IP: st.IP, Version: st.Version, Servers: n,
	})
}

func (s *Server) extConnect(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID string `json:"id"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	if err := s.m.Connect(req.ID); err != nil {
		writeError(w, http.StatusBadRequest, "connect_failed", err.Error())
		return
	}
	s.extStatus(w, r)
}

func (s *Server) extDisconnect(w http.ResponseWriter, r *http.Request) {
	s.m.Disconnect()
	s.extStatus(w, r)
}

func (s *Server) extServers(w http.ResponseWriter, r *http.Request) {
	out := []*extServer{}
	for _, e := range s.m.Servers() {
		if e.Kind == "wireguard" {
			e := e
			out = append(out, toExtServer(&e))
		}
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) extDashboard(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"url": s.URL()})
}

func (s *Server) requireToken(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		got := r.Header.Get("X-PVPN-Token")
		if subtle.ConstantTimeCompare([]byte(got), []byte(s.token)) != 1 {
			writeError(w, http.StatusForbidden, "bad_token", "invalid or missing token; reload the page")
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		h(w, r)
	}
}

func (s *Server) index(w http.ResponseWriter, r *http.Request) {
	if subtle.ConstantTimeCompare([]byte(r.URL.Query().Get("k")), []byte(s.key)) != 1 {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusForbidden)
		io.WriteString(w, `<!doctype html><meta charset="utf-8"><title>PortableVPN</title>`+
			`<body style="font-family:system-ui,sans-serif;max-width:36em;margin:3em auto;line-height:1.6">`+
			`<h2>PortableVPN</h2><p>Open the dashboard from the PortableVPN tray icon or by starting PortableVPN.exe again.</p>`+
			`<p dir="rtl" lang="ar">افتح لوحة التحكم من أيقونة PortableVPN بجانب الساعة أو بتشغيل PortableVPN.exe مرة أخرى.</p></body>`)
		return
	}
	data, err := fs.ReadFile(s.assets, "index.html")
	if err != nil {
		http.Error(w, "missing index", http.StatusInternalServerError)
		return
	}
	lang := s.m.Settings().Language
	data = bytes.ReplaceAll(data, []byte("{{TOKEN}}"), []byte(s.token))
	data = bytes.ReplaceAll(data, []byte("{{LANG}}"), []byte(lang))
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Cache-Control", "no-store")
	h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self'; "+
		"script-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
	w.Write(data)
}

func (s *Server) asset(w http.ResponseWriter, r *http.Request) {
	name := path.Base(r.PathValue("file"))
	if name == "index.html" {
		http.NotFound(w, r)
		return
	}
	data, err := fs.ReadFile(s.assets, name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	ct := mime.TypeByExtension(path.Ext(name))
	if ct == "" {
		ct = "application/octet-stream"
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("Cache-Control", "no-cache")
	w.Write(data)
}

func (s *Server) ping(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"app": AppID, "version": s.m.Status().Version})
}

func (s *Server) status(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.m.Status())
}

func (s *Server) servers(w http.ResponseWriter, r *http.Request) {
	list := s.m.Servers()
	if list == nil {
		list = []core.ServerEntry{}
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) importServer(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name    string `json:"name"`
		Content string `json:"content"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	e, err := s.m.Import(req.Name, []byte(req.Content))
	if err != nil {
		code := "invalid_config"
		if strings.Contains(err.Error(), "OpenVPN") {
			code = "openvpn"
		}
		writeError(w, http.StatusBadRequest, code, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, e)
}

func (s *Server) deleteServer(w http.ResponseWriter, r *http.Request) {
	if err := s.m.Delete(r.PathValue("id")); err != nil {
		writeError(w, http.StatusBadRequest, "delete_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) connect(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID string `json:"id"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	if err := s.m.Connect(req.ID); err != nil {
		writeError(w, http.StatusBadRequest, "connect_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.m.Status())
}

func (s *Server) disconnect(w http.ResponseWriter, r *http.Request) {
	s.m.Disconnect()
	writeJSON(w, http.StatusOK, s.m.Status())
}

func (s *Server) checkIP(w http.ResponseWriter, r *http.Request) {
	go s.m.CheckIP()
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) getSettings(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.m.Settings())
}

func (s *Server) putSettings(w http.ResponseWriter, r *http.Request) {
	st := s.m.Settings()
	if !readJSON(w, r, &st) { // fields not sent keep their value
		return
	}
	if err := s.m.UpdateSettings(st); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_settings", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.m.Settings())
}

func (s *Server) logs(w http.ResponseWriter, r *http.Request) {
	since, _ := strconv.Atoi(r.URL.Query().Get("since"))
	lines := s.m.Log().Since(since)
	if lines == nil {
		lines = []core.LogLine{}
	}
	writeJSON(w, http.StatusOK, lines)
}

func (s *Server) openFolder(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Which string `json:"which"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	st := s.m.Status()
	dir := st.ConfigDir
	if req.Which == "data" {
		dir = st.DataDir
	}
	if s.hooks.OpenFolder == nil {
		writeError(w, http.StatusNotImplemented, "unsupported", "opening folders is not supported here")
		return
	}
	if err := s.hooks.OpenFolder(dir); err != nil {
		writeError(w, http.StatusInternalServerError, "open_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"path": dir})
}

func (s *Server) quit(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
	if s.hooks.Quit != nil {
		go func() {
			time.Sleep(200 * time.Millisecond)
			s.hooks.Quit()
		}()
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(true)
	enc.Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, map[string]string{"error": msg, "code": code})
}

func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	body := http.MaxBytesReader(w, r.Body, 256<<10)
	dec := json.NewDecoder(body)
	if err := dec.Decode(v); err != nil && !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid request: "+err.Error())
		return false
	}
	return true
}
