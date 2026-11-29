// Package core ties everything together: the configuration files, the
// WireGuard tunnel, the local proxy and the system proxy setting.
package core

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"github.com/ahmedalgarbani/portable-vpn/internal/proxy"
	"github.com/ahmedalgarbani/portable-vpn/internal/sysproxy"
	"github.com/ahmedalgarbani/portable-vpn/internal/tunnel"
	"github.com/ahmedalgarbani/portable-vpn/internal/wgconf"
)

// State of the VPN connection.
type State string

const (
	StateDisconnected State = "disconnected"
	StateConnecting   State = "connecting"
	StateConnected    State = "connected"
)

// unhealthyAfter: WireGuard refreshes the session every two minutes while
// the server answers; after 180 s without a handshake no traffic can flow.
const unhealthyAfter = 185 * time.Second

// Options configure a Manager.
type Options struct {
	DataDir   string
	ConfigDir string
	Version   string
	// ProxyHost is the address the local proxy listens on (default 127.0.0.1).
	ProxyHost string
	// NewBind and Lookup are test hooks passed to the tunnel.
	TunnelOptions tunnel.Options
}

// Status is the snapshot shown by the dashboard and the tray icon.
type Status struct {
	State         State        `json:"state"`
	Reconnecting  bool         `json:"reconnecting"`
	ErrorCode     string       `json:"error_code,omitempty"`
	Error         string       `json:"error,omitempty"`
	Server        *ServerEntry `json:"server,omitempty"`
	Endpoint      string       `json:"endpoint,omitempty"`
	ConnectedAt   *time.Time   `json:"connected_at,omitempty"`
	LastHandshake *time.Time   `json:"last_handshake,omitempty"`
	Healthy       bool         `json:"healthy"`
	RxBytes       uint64       `json:"rx_bytes"`
	TxBytes       uint64       `json:"tx_bytes"`
	RxRate        float64      `json:"rx_rate"`
	TxRate        float64      `json:"tx_rate"`
	ActiveConns   int64        `json:"active_conns"`

	ProxyAddr  string `json:"proxy_addr,omitempty"`
	ProxyError string `json:"proxy_error,omitempty"`

	SystemProxySupported bool   `json:"system_proxy_supported"`
	SystemProxyActive    bool   `json:"system_proxy_active"`
	SystemProxyError     string `json:"system_proxy_error,omitempty"`

	IPState string `json:"ip_state"` // "", "checking", "done", "failed"
	IP      IPInfo `json:"ip"`

	Version   string `json:"version"`
	DataDir   string `json:"data_dir"`
	ConfigDir string `json:"config_dir"`
}

// Manager is safe for concurrent use.
type Manager struct {
	opts         Options
	log          *Logger
	store        *store
	sys          *sysproxy.Manager
	settingsPath string

	mu           sync.Mutex
	settings     Settings
	state        State
	reconnecting bool
	errCode      string
	errText      string
	server       *ServerEntry
	cfg          *wgconf.Config
	tun          *tunnel.Tunnel
	gen          uint64
	cancel       context.CancelFunc
	connectedAt  time.Time
	healthy      bool
	stats        tunnel.Stats
	rxRate       float64
	txRate       float64
	ipState      string
	ip           IPInfo
	proxy        *proxy.Server
	proxyErr     string
	sysErr       string
	closed       bool

	// subMu only guards subs; it is never held while taking mu, so
	// notify() may be called from anywhere (including the logger).
	subMu sync.Mutex
	subs  map[chan struct{}]struct{}
}

// New creates the manager and loads the settings. Call Start next.
func New(opts Options) (*Manager, error) {
	if opts.ProxyHost == "" {
		opts.ProxyHost = "127.0.0.1"
	}
	for _, d := range []string{opts.DataDir, opts.ConfigDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return nil, err
		}
	}
	m := &Manager{
		opts:         opts,
		log:          newLogger(filepath.Join(opts.DataDir, "portablevpn.log"), 1000),
		store:        &store{dir: opts.ConfigDir},
		sys:          sysproxy.NewManager(filepath.Join(opts.DataDir, "system-proxy-backup.json")),
		settingsPath: filepath.Join(opts.DataDir, "settings.json"),
		state:        StateDisconnected,
		subs:         map[chan struct{}]struct{}{},
	}
	m.log.notify = m.notify
	s, err := loadSettings(m.settingsPath)
	m.settings = s
	m.log.SetDebug(s.Debug)
	m.log.Infof("PortableVPN %s starting", opts.Version)
	if err != nil {
		m.log.Warnf("%v", err)
	}
	return m, nil
}

// Log gives access to the log.
func (m *Manager) Log() *Logger { return m.log }

// Start repairs a system proxy left over by a crash, opens the local proxy
// and, if configured, connects to the last server.
func (m *Manager) Start() {
	if restored, err := m.sys.Recover(); err != nil {
		m.log.Warnf("Could not restore the previous system proxy setting: %v", err)
	} else if restored {
		m.log.Infof("Restored the system proxy setting left by a previous run")
	}
	m.mu.Lock()
	port := m.settings.ProxyPort
	m.mu.Unlock()
	if err := m.startProxy(port); err != nil {
		m.log.Errorf("Could not start the local proxy: %v", err)
	}
	m.mu.Lock()
	auto, last := m.settings.AutoConnect, m.settings.LastServer
	m.mu.Unlock()
	if auto && last != "" {
		if err := m.Connect(last); err != nil {
			m.log.Warnf("Auto-connect: %v", err)
		}
	}
}

func (m *Manager) startProxy(port int) error {
	m.mu.Lock()
	if m.proxy != nil && int(m.proxy.Addr().Port()) == port {
		m.mu.Unlock()
		return nil // already there
	}
	m.mu.Unlock()
	var ln *proxy.Server
	var err error
	tried := []int{port}
	for i := 1; i <= 10; i++ {
		if port+i <= 65535 {
			tried = append(tried, port+i)
		}
	}
	tried = append(tried, 0)
	for _, p := range tried {
		ln, err = proxy.Listen(net.JoinHostPort(m.opts.ProxyHost, strconv.Itoa(p)), m.log.Debugf)
		if err == nil {
			break
		}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if err != nil {
		m.proxyErr = err.Error()
		return err
	}
	old := m.proxy
	m.proxy = ln
	m.proxyErr = ""
	if m.tun != nil && m.state == StateConnected {
		ln.SetBackend(m.tun)
	}
	if got := int(ln.Addr().Port()); got != port {
		m.log.Warnf("Port %d is busy, the proxy uses port %d instead", port, got)
	}
	m.log.Infof("Local proxy (HTTP + SOCKS5) listening on %s", ln.Addr())
	if old != nil {
		go old.Close()
	}
	return nil
}

// ProxyAddr returns the address of the local proxy ("" if it failed).
func (m *Manager) ProxyAddr() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.proxy == nil {
		return ""
	}
	return m.proxy.Addr().String()
}

// Subscribe returns a channel that receives a value whenever the state may
// have changed. Call the returned function to unsubscribe.
func (m *Manager) Subscribe() (<-chan struct{}, func()) {
	ch := make(chan struct{}, 1)
	m.subMu.Lock()
	m.subs[ch] = struct{}{}
	m.subMu.Unlock()
	return ch, func() {
		m.subMu.Lock()
		delete(m.subs, ch)
		m.subMu.Unlock()
	}
}

// notify wakes all subscribers. It never blocks and may be called with or
// without mu held.
func (m *Manager) notify() {
	m.subMu.Lock()
	defer m.subMu.Unlock()
	for ch := range m.subs {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
}

// Servers lists the configuration files.
func (m *Manager) Servers() []ServerEntry { return m.store.list() }

// Import stores a new configuration file.
func (m *Manager) Import(name string, data []byte) (ServerEntry, error) {
	e, err := m.store.importFile(name, data)
	if err != nil {
		m.log.Warnf("Import of %q failed: %v", name, err)
		return e, err
	}
	m.log.Infof("Imported %s (%s)", e.ID, e.Name)
	m.notify()
	return e, nil
}

// Delete removes a configuration file (disconnecting first if needed).
func (m *Manager) Delete(id string) error {
	m.mu.Lock()
	inUse := m.server != nil && m.server.ID == id && m.state != StateDisconnected
	m.mu.Unlock()
	if inUse {
		m.Disconnect()
	}
	if err := m.store.remove(id); err != nil {
		return err
	}
	m.log.Infof("Deleted %s", id)
	m.mu.Lock()
	if m.settings.LastServer == id {
		m.settings.LastServer = ""
	}
	delete(m.settings.LastGoodPort, id)
	m.saveSettingsLocked()
	m.mu.Unlock()
	m.notify()
	return nil
}

// Connect starts connecting to the server stored in file id (or the last
// used one when id is empty). It returns once the attempt has started.
func (m *Manager) Connect(id string) error {
	if id == "" {
		m.mu.Lock()
		id = m.settings.LastServer
		m.mu.Unlock()
		if id == "" {
			if list := m.store.list(); len(list) > 0 && list[0].Kind == "wireguard" {
				id = list[0].ID
			}
		}
		if id == "" {
			return errors.New("no server configuration found: import a WireGuard .conf file first")
		}
	}
	cfg, entry, err := m.store.load(id)
	if err != nil {
		return err
	}
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return errors.New("shutting down")
	}
	m.gen++
	gen := m.gen
	if m.cancel != nil {
		m.cancel()
	}
	old := m.tun
	m.tun = nil
	m.state = StateConnecting
	m.reconnecting = false
	m.errCode, m.errText = "", ""
	m.server = &entry
	m.cfg = cfg
	m.healthy = false
	m.ip, m.ipState = IPInfo{}, ""
	m.rxRate, m.txRate = 0, 0
	m.stats = tunnel.Stats{}
	ctx, cancel := context.WithCancel(context.Background())
	m.cancel = cancel
	px := m.proxy
	m.notify()
	m.mu.Unlock()

	if old != nil {
		if px != nil {
			px.SetBackend(nil)
		}
		old.Close()
	}
	m.log.Infof("Connecting to %s (%s)", entry.Name, entry.ID)
	go m.runConnect(ctx, gen, cfg, entry, false)
	return nil
}

// Disconnect closes the tunnel and restores the system proxy.
func (m *Manager) Disconnect() {
	m.mu.Lock()
	m.gen++
	if m.cancel != nil {
		m.cancel()
		m.cancel = nil
	}
	t := m.tun
	wasActive := m.state != StateDisconnected
	m.tun = nil
	m.state = StateDisconnected
	m.reconnecting = false
	m.errCode, m.errText = "", ""
	m.server = nil
	m.cfg = nil
	m.healthy = false
	m.ip, m.ipState = IPInfo{}, ""
	px := m.proxy
	m.notify()
	m.mu.Unlock()
	// Restore the Windows proxy first: during a Windows shutdown this is the
	// step that must not be lost.
	m.disableSystemProxy()
	if px != nil {
		px.SetBackend(nil)
	}
	if t != nil {
		t.Close()
	}
	if wasActive {
		m.log.Infof("Disconnected")
	}
	m.notify()
}

func (m *Manager) portsFor(entry ServerEntry, cfg *wgconf.Config) []uint16 {
	m.mu.Lock()
	mode := m.settings.PortMode
	lastGood := m.settings.LastGoodPort[entry.ID]
	m.mu.Unlock()
	filePort := cfg.Peers[0].EndpointPort
	switch mode {
	case "file":
		return []uint16{filePort}
	case "auto", "":
		ports := []uint16{}
		if lastGood != 0 {
			ports = append(ports, lastGood)
		}
		ports = append(ports, filePort)
		if entry.Proton {
			ports = append(ports, wgconf.ProtonWireGuardPorts...)
		}
		return ports
	default:
		n, _ := strconv.Atoi(mode)
		return []uint16{uint16(n)}
	}
}

func (m *Manager) runConnect(ctx context.Context, gen uint64, cfg *wgconf.Config, entry ServerEntry, retry bool) {
	m.mu.Lock()
	opts := m.opts.TunnelOptions
	opts.MTU = m.settings.MTU
	opts.DefaultKeepalive = m.settings.Keepalive
	m.mu.Unlock()
	opts.Ports = m.portsFor(entry, cfg)
	opts.Logf = m.log.Infof
	opts.Debugf = m.log.Debugf

	backoff := 5 * time.Second
	for {
		t, err := tunnel.Start(ctx, cfg, opts)
		m.mu.Lock()
		if gen != m.gen {
			m.mu.Unlock()
			if t != nil {
				t.Close()
			}
			return
		}
		if err == nil {
			m.tun = t
			m.state = StateConnected
			m.reconnecting = false
			m.errCode, m.errText = "", ""
			if !retry || m.connectedAt.IsZero() {
				m.connectedAt = time.Now()
			}
			m.healthy = true
			m.settings.LastServer = entry.ID
			if m.settings.LastGoodPort == nil {
				m.settings.LastGoodPort = map[string]uint16{}
			}
			m.settings.LastGoodPort[entry.ID] = t.Endpoint().Port()
			m.saveSettingsLocked()
			useSys := m.settings.SystemProxy
			px := m.proxy
			m.notify()
			m.mu.Unlock()

			if px != nil {
				px.SetBackend(t)
			}
			m.log.Infof("Connected to %s via %s", entry.Name, t.Endpoint())
			if useSys {
				m.enableSystemProxy()
			}
			go m.monitor(ctx, gen, t, cfg, entry)
			go m.CheckIP()
			return
		}
		if !retry || errors.Is(err, context.Canceled) {
			m.state = StateDisconnected
			m.errCode, m.errText = classifyError(err), err.Error()
			m.server = nil
			if m.cancel != nil {
				m.cancel()
				m.cancel = nil
			}
			m.notify()
			m.mu.Unlock()
			if !errors.Is(err, context.Canceled) {
				m.log.Errorf("Connection failed: %v", explain(err))
			}
			m.disableSystemProxy()
			m.notify()
			return
		}
		// Reconnecting: keep trying; the system proxy stays on so that
		// nothing leaks around the VPN in the meantime.
		m.errCode, m.errText = classifyError(err), err.Error()
		m.notify()
		m.mu.Unlock()
		m.log.Warnf("Reconnect failed (%v), retrying in %s", err, backoff)
		select {
		case <-ctx.Done():
			return
		case <-time.After(backoff):
		}
		if backoff *= 2; backoff > time.Minute {
			backoff = time.Minute
		}
	}
}

func (m *Manager) monitor(ctx context.Context, gen uint64, t *tunnel.Tunnel, cfg *wgconf.Config, entry ServerEntry) {
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	var lastRx, lastTx uint64
	var lastAt time.Time
	var unhealthySince time.Time
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.Done():
			return
		case <-tick.C:
		}
		st, err := t.Stats()
		if err != nil {
			continue
		}
		now := time.Now()
		m.mu.Lock()
		if gen != m.gen {
			m.mu.Unlock()
			return
		}
		if !lastAt.IsZero() {
			dt := now.Sub(lastAt).Seconds()
			if dt > 0 && st.RxBytes >= lastRx && st.TxBytes >= lastTx {
				// Smooth the rate a little so the numbers do not jump.
				m.rxRate = 0.5*m.rxRate + 0.5*float64(st.RxBytes-lastRx)/dt
				m.txRate = 0.5*m.txRate + 0.5*float64(st.TxBytes-lastTx)/dt
			}
		}
		lastRx, lastTx, lastAt = st.RxBytes, st.TxBytes, now
		m.stats = st
		healthy := !st.LastHandshake.IsZero() && now.Sub(st.LastHandshake) < unhealthyAfter
		changed := healthy != m.healthy
		m.healthy = healthy
		auto := m.settings.AutoReconnect
		reconnect := false
		if healthy {
			unhealthySince = time.Time{}
		} else {
			if unhealthySince.IsZero() {
				unhealthySince = now
			}
			if auto && now.Sub(unhealthySince) > 45*time.Second {
				reconnect = true
			}
		}
		if changed {
			m.notify()
		}
		if reconnect {
			// Replace the tunnel; it may have been the network that changed.
			m.gen++
			newGen := m.gen
			m.tun = nil
			m.state = StateConnecting
			m.reconnecting = true
			px := m.proxy
			m.notify()
			m.mu.Unlock()
			m.log.Warnf("The server has not answered for %s, reconnecting", now.Sub(st.LastHandshake).Round(time.Second))
			if px != nil {
				px.SetBackend(nil)
			}
			t.Close()
			go m.runConnect(ctx, newGen, cfg, entry, true)
			return
		}
		m.mu.Unlock()
		if changed {
			if healthy {
				m.log.Infof("The server is answering again")
			} else {
				m.log.Warnf("No answer from the server for a while; the network may be down")
			}
		}
	}
}

// CheckIP looks up the public IP address through the tunnel.
func (m *Manager) CheckIP() {
	m.mu.Lock()
	t, gen := m.tun, m.gen
	if t == nil || m.state != StateConnected {
		m.mu.Unlock()
		return
	}
	m.ipState = "checking"
	m.notify()
	m.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	info, err := checkPublicIP(ctx, t.DialContext)
	m.mu.Lock()
	defer m.mu.Unlock()
	if gen != m.gen {
		return
	}
	if err != nil {
		m.ipState = "failed"
		m.log.Warnf("Could not determine the public IP address: %v", err)
	} else {
		m.ipState = "done"
		m.ip = info
		m.log.Infof("Public IP address through the VPN: %s %s", info.IP, info.Country)
	}
	m.notify()
}

func (m *Manager) enableSystemProxy() {
	addr := m.ProxyAddr()
	if addr == "" {
		return
	}
	if !sysproxy.Supported() {
		return
	}
	err := m.sys.Enable(addr)
	m.mu.Lock()
	if err != nil {
		m.sysErr = err.Error()
	} else {
		m.sysErr = ""
	}
	// The user may have disconnected while the setting was being changed
	// (Disconnect found nothing to restore yet): undo it in that case.
	disconnected := m.state == StateDisconnected || m.closed
	m.mu.Unlock()
	if err != nil {
		m.log.Errorf("Could not set the Windows proxy: %v", err)
	} else if disconnected {
		m.disableSystemProxy()
	} else {
		m.log.Infof("Windows proxy set to %s (browsers now use the VPN)", addr)
	}
	m.notify()
}

func (m *Manager) disableSystemProxy() {
	if !m.sys.Active() {
		return
	}
	if err := m.sys.Disable(); err != nil {
		m.log.Errorf("Could not restore the Windows proxy: %v", err)
		return
	}
	m.log.Infof("Windows proxy setting restored")
}

// Status returns a snapshot of the current state.
func (m *Manager) Status() Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	st := Status{
		State:                m.state,
		Reconnecting:         m.reconnecting,
		ErrorCode:            m.errCode,
		Error:                m.errText,
		Healthy:              m.healthy,
		ProxyError:           m.proxyErr,
		SystemProxySupported: sysproxy.Supported(),
		SystemProxyActive:    m.sys.Active(),
		SystemProxyError:     m.sysErr,
		IPState:              m.ipState,
		IP:                   m.ip,
		Version:              m.opts.Version,
		DataDir:              m.opts.DataDir,
		ConfigDir:            m.opts.ConfigDir,
	}
	if m.server != nil {
		s := *m.server
		st.Server = &s
	}
	if m.proxy != nil {
		st.ProxyAddr = m.proxy.Addr().String()
		st.ActiveConns = m.proxy.ActiveConnections()
	}
	if m.state == StateConnected && m.tun != nil {
		st.Endpoint = m.tun.Endpoint().String()
		ca := m.connectedAt
		st.ConnectedAt = &ca
		if !m.stats.LastHandshake.IsZero() {
			hs := m.stats.LastHandshake
			st.LastHandshake = &hs
		}
		st.RxBytes, st.TxBytes = m.stats.RxBytes, m.stats.TxBytes
		st.RxRate, st.TxRate = m.rxRate, m.txRate
	}
	return st
}

// Settings returns the current settings (without internal fields).
func (m *Manager) Settings() Settings {
	m.mu.Lock()
	defer m.mu.Unlock()
	s := m.settings
	s.LastGoodPort = nil
	s.ExtToken = ""
	return s
}

// ExtensionToken returns the secret the paired browser extension sends with
// every request, creating it on first use.
func (m *Manager) ExtensionToken() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.settings.ExtToken == "" {
		m.settings.ExtToken = randomHex(16)
		m.saveSettingsLocked()
	}
	return m.settings.ExtToken
}

// ResetExtensionToken replaces the extension secret, unpairing the
// extension until the new code is entered.
func (m *Manager) ResetExtensionToken() string {
	m.mu.Lock()
	m.settings.ExtToken = randomHex(16)
	m.saveSettingsLocked()
	tok := m.settings.ExtToken
	m.mu.Unlock()
	m.log.Infof("Browser extension pairing code renewed")
	return tok
}

// CheckExtensionToken reports whether tok is the current extension secret.
func (m *Manager) CheckExtensionToken(tok string) bool {
	m.mu.Lock()
	cur := m.settings.ExtToken
	m.mu.Unlock()
	return cur != "" && subtle.ConstantTimeCompare([]byte(tok), []byte(cur)) == 1
}

func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err) // crypto/rand never fails on supported platforms
	}
	return hex.EncodeToString(b)
}

// UpdateSettings validates and applies new settings.
func (m *Manager) UpdateSettings(s Settings) error {
	if err := s.Validate(); err != nil {
		return err
	}
	m.mu.Lock()
	old := m.settings
	s.LastServer = old.LastServer
	s.LastGoodPort = old.LastGoodPort
	s.ExtToken = old.ExtToken
	if s.PortMode != old.PortMode {
		s.LastGoodPort = nil // the user wants a different port strategy
	}
	m.settings = s
	m.saveSettingsLocked()
	connected := m.state == StateConnected
	started := m.proxy != nil
	m.mu.Unlock()
	m.log.SetDebug(s.Debug)

	if s.ProxyPort != old.ProxyPort && started {
		if err := m.startProxy(s.ProxyPort); err != nil {
			m.log.Errorf("Could not move the proxy to port %d: %v", s.ProxyPort, err)
		} else if m.sys.Active() {
			m.enableSystemProxy()
		}
	}
	if s.SystemProxy != old.SystemProxy && connected {
		if s.SystemProxy {
			m.enableSystemProxy()
		} else {
			m.disableSystemProxy()
		}
	}
	m.notify()
	return nil
}

func (m *Manager) saveSettingsLocked() {
	if err := saveSettings(m.settingsPath, m.settings); err != nil {
		m.log.Warnf("Could not save the settings: %v", err)
	}
}

// Shutdown disconnects, restores the system proxy and stops the proxy.
func (m *Manager) Shutdown() {
	m.Disconnect()
	m.mu.Lock()
	m.closed = true
	px := m.proxy
	m.proxy = nil
	m.mu.Unlock()
	if px != nil {
		px.Close()
	}
	m.log.Infof("PortableVPN stopped")
	m.log.Close()
}

func classifyError(err error) string {
	switch {
	case err == nil:
		return ""
	case errors.Is(err, tunnel.ErrNoHandshake):
		return "no_handshake"
	case errors.Is(err, wgconf.ErrOpenVPN):
		return "openvpn"
	}
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return "resolve"
	}
	return "other"
}

func explain(err error) string {
	if errors.Is(err, tunnel.ErrNoHandshake) {
		return err.Error() + " — the network may block VPN (UDP) traffic, the server may be down, or this " +
			"configuration was revoked in your Proton account. Try another server, or another port in Settings."
	}
	return err.Error()
}
