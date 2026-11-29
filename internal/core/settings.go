package core

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Settings are persisted in data/settings.json next to the program.
type Settings struct {
	// ProxyPort is the local HTTP+SOCKS5 proxy port on 127.0.0.1.
	ProxyPort int `json:"proxy_port"`
	// SystemProxy makes Windows (and so the browsers) use the proxy while
	// connected.
	SystemProxy bool `json:"system_proxy"`
	// AutoConnect connects to LastServer when the program starts.
	AutoConnect bool   `json:"auto_connect"`
	LastServer  string `json:"last_server"`
	// PortMode is "auto" (file port, then Proton's alternative ports),
	// "file" (only the port in the file) or a port number.
	PortMode string `json:"port_mode"`
	// MTU of the tunnel, 0 = automatic.
	MTU int `json:"mtu"`
	// Keepalive in seconds for configs that do not set PersistentKeepalive.
	Keepalive int `json:"keepalive"`
	// Language of the interface: "" (automatic), "ar" or "en".
	Language string `json:"language"`
	// AppWindow opens the dashboard in a browser "app" window (no tabs or
	// address bar) instead of a normal tab.
	AppWindow bool `json:"app_window"`
	// AutoReconnect restarts the tunnel when the server stops answering.
	AutoReconnect bool `json:"auto_reconnect"`
	// Debug writes the verbose WireGuard log.
	Debug bool `json:"debug"`
	// LastGoodPort remembers, per server file, the port that answered last
	// time, so blocked ports are not retried first.
	LastGoodPort map[string]uint16 `json:"last_good_port,omitempty"`
	// ExtToken authenticates the paired browser extension.
	ExtToken string `json:"ext_token,omitempty"`
}

// DefaultSettings returns the settings used on first start.
func DefaultSettings() Settings {
	return Settings{
		ProxyPort:     1080,
		SystemProxy:   true,
		PortMode:      "auto",
		Keepalive:     25,
		AppWindow:     true,
		AutoReconnect: true,
	}
}

// Validate checks and normalises the settings.
func (s *Settings) Validate() error {
	if s.ProxyPort < 1 || s.ProxyPort > 65535 {
		return fmt.Errorf("proxy port must be between 1 and 65535")
	}
	switch s.PortMode {
	case "", "auto":
		s.PortMode = "auto"
	case "file":
	default:
		n, err := strconv.Atoi(strings.TrimSpace(s.PortMode))
		if err != nil || n < 1 || n > 65535 {
			return fmt.Errorf("invalid server port %q", s.PortMode)
		}
		s.PortMode = strconv.Itoa(n)
	}
	if s.MTU != 0 && (s.MTU < 1280 || s.MTU > 1500) {
		return fmt.Errorf("MTU must be between 1280 and 1500 (or 0 for automatic)")
	}
	if s.Keepalive < 0 || s.Keepalive > 600 {
		return fmt.Errorf("keepalive must be between 0 and 600 seconds")
	}
	switch s.Language {
	case "", "ar", "en":
	default:
		s.Language = ""
	}
	return nil
}

func loadSettings(path string) (Settings, error) {
	s := DefaultSettings()
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	if err := json.Unmarshal(data, &s); err != nil {
		return DefaultSettings(), fmt.Errorf("settings file is damaged, using defaults: %w", err)
	}
	if err := s.Validate(); err != nil {
		d := DefaultSettings()
		d.LastServer = s.LastServer
		d.ExtToken = s.ExtToken
		return d, fmt.Errorf("invalid settings, using defaults: %w", err)
	}
	return s, nil
}

func saveSettings(path string, s Settings) error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
