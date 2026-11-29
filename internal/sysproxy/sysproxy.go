// Package sysproxy points the current user's system proxy setting at the
// local proxy, and puts the previous setting back afterwards.
//
// On Windows this uses the WinINET per-connection options of the current
// user (the same thing "Settings > Network > Proxy" changes), which does not
// need administrator rights. Browsers such as Edge, Chrome and Firefox (with
// its default "use system proxy settings") follow it.
package sysproxy

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// ErrUnsupported is returned on platforms without an implementation.
var ErrUnsupported = errors.New("changing the system proxy is not supported on this platform")

// Settings is a snapshot of the user's proxy configuration.
type Settings struct {
	// Windows PROXY_TYPE_* flags (direct, manual proxy, PAC URL, auto-detect).
	Flags         uint32 `json:"flags"`
	Server        string `json:"server"`
	Bypass        string `json:"bypass"`
	AutoConfigURL string `json:"autoconfig_url"`
}

// Flag values, identical to the Windows PROXY_TYPE_* constants.
const (
	FlagDirect       = 0x1
	FlagProxy        = 0x2
	FlagAutoProxyURL = 0x4
	FlagAutoDetect   = 0x8
)

// DefaultBypass keeps local and private addresses off the proxy.
const DefaultBypass = "localhost;127.*;10.*;172.16.*;172.17.*;172.18.*;172.19.*;172.20.*;172.21.*;172.22.*;" +
	"172.23.*;172.24.*;172.25.*;172.26.*;172.27.*;172.28.*;172.29.*;172.30.*;172.31.*;192.168.*;169.254.*;[::1];<local>"

// backup is written to disk while our proxy is active, so a crash, a forced
// shutdown or "End task" can be repaired on the next start.
type backup struct {
	Original Settings `json:"original"`
	Ours     string   `json:"ours"` // the server string we set
}

// Manager applies and restores the system proxy.
type Manager struct {
	backupPath string

	mu     sync.Mutex
	active string // server string currently applied by us, "" if none
}

// NewManager creates a manager that keeps its crash backup at backupPath.
func NewManager(backupPath string) *Manager {
	return &Manager{backupPath: backupPath}
}

// Supported reports whether this platform can change the system proxy.
func Supported() bool { return supported }

// Active reports whether our proxy setting is currently applied.
func (m *Manager) Active() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.active != ""
}

// Enable points the system proxy at addr ("127.0.0.1:1080").
func (m *Manager) Enable(addr string) error {
	if !supported {
		return ErrUnsupported
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	cur, err := query()
	if err != nil {
		return err
	}
	b, haveBackup := m.readBackup()
	if !haveBackup || !isOurs(cur, b.Ours) {
		// cur is the user's own setting: remember it.
		b = backup{Original: cur}
	}
	b.Ours = addr
	if err := m.writeBackup(b); err != nil {
		return err
	}
	want := Settings{Flags: FlagDirect | FlagProxy, Server: addr, Bypass: DefaultBypass}
	if err := apply(want); err != nil {
		return err
	}
	got, err := query()
	if err == nil && !isOurs(got, addr) {
		apply(b.Original)
		m.removeBackup()
		return errors.New("Windows did not accept the proxy setting (it may be locked by a group policy)")
	}
	m.active = addr
	return nil
}

// Disable restores the setting saved by Enable. It is a no-op when our
// proxy is not applied.
func (m *Manager) Disable() error {
	if !supported {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.active = ""
	return m.restoreLocked()
}

// Recover undoes a proxy setting left behind by a previous run that did not
// exit cleanly. It returns true when something was restored.
func (m *Manager) Recover() (bool, error) {
	if !supported {
		return false, nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.readBackup(); !ok {
		return false, nil
	}
	return true, m.restoreLocked()
}

func (m *Manager) restoreLocked() error {
	b, ok := m.readBackup()
	if !ok {
		return nil
	}
	cur, err := query()
	if err != nil {
		return err
	}
	if isOurs(cur, b.Ours) {
		if err := apply(b.Original); err != nil {
			return err
		}
	}
	// If the setting is no longer ours the user changed it in the meantime:
	// leave their choice alone.
	m.removeBackup()
	return nil
}

func isOurs(s Settings, ours string) bool {
	return ours != "" && s.Flags&FlagProxy != 0 && strings.EqualFold(strings.TrimSpace(s.Server), ours)
}

func (m *Manager) readBackup() (backup, bool) {
	var b backup
	data, err := os.ReadFile(m.backupPath)
	if err != nil {
		return b, false
	}
	if json.Unmarshal(data, &b) != nil || b.Ours == "" {
		return b, false
	}
	return b, true
}

func (m *Manager) writeBackup(b backup) error {
	data, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(m.backupPath), 0o755); err != nil {
		return err
	}
	tmp := m.backupPath + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, m.backupPath)
}

func (m *Manager) removeBackup() {
	os.Remove(m.backupPath)
}

// Current returns the current system proxy settings.
func Current() (Settings, error) {
	if !supported {
		return Settings{}, ErrUnsupported
	}
	return query()
}

// ResetIfLocal switches a manual proxy that points at 127.0.0.1 off. It is
// used by "-reset-proxy" when no backup exists (for example after the data
// folder was deleted while the proxy was on).
func ResetIfLocal() (bool, error) {
	if !supported {
		return false, ErrUnsupported
	}
	cur, err := query()
	if err != nil {
		return false, err
	}
	server := strings.TrimSpace(cur.Server)
	if cur.Flags&FlagProxy == 0 || !(strings.HasPrefix(server, "127.0.0.1:") || strings.HasPrefix(strings.ToLower(server), "localhost:")) {
		return false, nil
	}
	cur.Flags = FlagDirect | cur.Flags&(FlagAutoProxyURL|FlagAutoDetect)
	return true, apply(cur)
}
