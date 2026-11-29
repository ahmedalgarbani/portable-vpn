// PortableVPN: a WireGuard VPN client for Windows that needs no installation
// and no administrator rights. See README.md.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/ahmedalgarbani/portable-vpn/internal/core"
	"github.com/ahmedalgarbani/portable-vpn/internal/sysproxy"
	"github.com/ahmedalgarbani/portable-vpn/internal/web"
	"github.com/ahmedalgarbani/portable-vpn/internal/wgconf"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "1.0.0"

const defaultUIPort = 47800

type app struct {
	m        *core.Manager
	ws       *web.Server
	dataDir  string
	instFile string
	quitCh   chan struct{}
	once     sync.Once
}

func main() {
	fs := flag.NewFlagSet("PortableVPN", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	dataFlag := fs.String("data", "", "folder for settings and logs (default: data next to the program)")
	configsFlag := fs.String("configs", "", "folder with the WireGuard .conf files (default: configs next to the program)")
	connectFlag := fs.String("connect", "", "connect to this configuration (file or server name) at start")
	hiddenFlag := fs.Bool("hidden", false, "do not open the dashboard at start")
	resetFlag := fs.Bool("reset-proxy", false, "restore the Windows proxy setting and exit")
	uiPortFlag := fs.Int("ui-port", defaultUIPort, "port of the dashboard on 127.0.0.1")
	versionFlag := fs.Bool("version", false, "print the version and exit")
	if err := fs.Parse(os.Args[1:]); err != nil {
		var b strings.Builder
		fs.SetOutput(&b)
		fs.PrintDefaults()
		showMessage("PortableVPN", fmt.Sprintf("%v\n\nOptions:\n%s", err, b.String()), true)
		os.Exit(2)
	}
	if *versionFlag {
		showMessage("PortableVPN", "PortableVPN "+version, false)
		return
	}

	dataDir, configDir, err := resolvePaths(*dataFlag, *configsFlag)
	if err != nil {
		showMessage("PortableVPN", "Cannot create the data folder:\n"+err.Error(), true)
		os.Exit(1)
	}

	if *resetFlag {
		resetProxy(dataDir)
		return
	}

	instFile := filepath.Join(dataDir, "instance.json")
	if u := runningInstance(instFile); u != "" {
		// Already running: just show its dashboard.
		openUI(u, true)
		return
	}

	m, err := core.New(core.Options{DataDir: dataDir, ConfigDir: configDir, Version: version})
	if err != nil {
		showMessage("PortableVPN", "Cannot start:\n"+err.Error(), true)
		os.Exit(1)
	}
	a := &app{m: m, dataDir: dataDir, instFile: instFile, quitCh: make(chan struct{})}
	adoptLooseConfigs(m)
	m.Start()

	ws, err := web.Listen(m, *uiPortFlag, web.Hooks{Quit: a.requestQuit, OpenFolder: openFolder})
	if err != nil {
		m.Shutdown()
		showMessage("PortableVPN", "Cannot start the dashboard:\n"+err.Error(), true)
		os.Exit(1)
	}
	a.ws = ws
	m.Log().Infof("Dashboard: http://127.0.0.1:%d/", ws.Port())
	writeInstance(instFile, ws.URL())

	if *connectFlag != "" {
		if id := findConfig(m, *connectFlag); id != "" {
			m.Connect(id)
		} else {
			m.Log().Warnf("-connect: no configuration named %q", *connectFlag)
		}
	}
	if !*hiddenFlag {
		go a.openDashboard()
	}
	runApp(a) // blocks until exit (tray on Windows, signals elsewhere)
	a.shutdown()
}

func (a *app) openDashboard() {
	openUI(a.ws.URL(), a.m.Settings().AppWindow)
}

// shutdown restores the system proxy first (the most important step when
// Windows is shutting down), then stops everything else.
func (a *app) shutdown() {
	a.once.Do(func() {
		a.m.Shutdown()
		if a.ws != nil {
			a.ws.Close()
		}
		os.Remove(a.instFile)
	})
}

func resolvePaths(dataFlag, configsFlag string) (string, string, error) {
	exeDir := "."
	if exe, err := os.Executable(); err == nil {
		if real, err := filepath.EvalSymlinks(exe); err == nil {
			exe = real
		}
		exeDir = filepath.Dir(exe)
	}
	data := dataFlag
	if data == "" {
		data = filepath.Join(exeDir, "data")
		if !writable(data) {
			// Read-only location (for example a write-protected USB stick).
			base, err := os.UserConfigDir()
			if err != nil {
				return "", "", err
			}
			data = filepath.Join(base, "PortableVPN")
		}
	}
	if err := os.MkdirAll(data, 0o755); err != nil {
		return "", "", err
	}
	configs := configsFlag
	if configs == "" {
		configs = filepath.Join(exeDir, "configs")
		if !writable(configs) {
			configs = filepath.Join(data, "configs")
		}
	}
	if err := os.MkdirAll(configs, 0o755); err != nil {
		return "", "", err
	}
	writeConfigsReadme(configs)
	abs := func(p string) string {
		if a, err := filepath.Abs(p); err == nil {
			return a
		}
		return p
	}
	return abs(data), abs(configs), nil
}

func writable(dir string) bool {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return false
	}
	f, err := os.CreateTemp(dir, ".write-test-*")
	if err != nil {
		return false
	}
	name := f.Name()
	f.Close()
	os.Remove(name)
	return true
}

const configsReadme = `Put your Proton VPN WireGuard configuration files (*.conf) in this folder,
or drag them onto the PortableVPN window.

Get them at https://account.protonvpn.com/downloads  ->  WireGuard configuration.
Each file contains a private key: do not share it.

ضع ملفات WireGuard الخاصة بـ Proton VPN (بامتداد ‎.conf) في هذا المجلد،
أو اسحبها إلى نافذة PortableVPN.
احصل عليها من account.protonvpn.com/downloads ثم WireGuard configuration.
كل ملف يحتوي على مفتاح خاص: لا تشاركه مع أحد.
`

func writeConfigsReadme(dir string) {
	p := filepath.Join(dir, "README.txt")
	if _, err := os.Stat(p); os.IsNotExist(err) {
		os.WriteFile(p, []byte(strings.ReplaceAll(configsReadme, "\n", "\r\n")), 0o644)
	}
}

// adoptLooseConfigs moves WireGuard files that the user dropped next to the
// program into the configs folder.
func adoptLooseConfigs(m *core.Manager) {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	dir := filepath.Dir(exe)
	st := m.Status()
	if filepath.Clean(dir) == filepath.Clean(st.ConfigDir) {
		return
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if e.IsDir() || !strings.EqualFold(filepath.Ext(e.Name()), ".conf") {
			continue
		}
		p := filepath.Join(dir, e.Name())
		data, err := os.ReadFile(p)
		if err != nil || len(data) > 64<<10 || wgconf.Detect(data) != wgconf.KindWireGuard {
			continue
		}
		if _, err := m.Import(e.Name(), data); err == nil {
			os.Remove(p)
			m.Log().Infof("Moved %s into the configs folder", e.Name())
		}
	}
}

func findConfig(m *core.Manager, name string) string {
	list := m.Servers()
	for _, s := range list {
		if s.Kind == "wireguard" && strings.EqualFold(s.ID, name) {
			return s.ID
		}
	}
	for _, s := range list {
		if s.Kind == "wireguard" && (strings.EqualFold(s.Name, name) || strings.EqualFold(strings.TrimSuffix(s.ID, ".conf"), name)) {
			return s.ID
		}
	}
	return ""
}

type instanceInfo struct {
	PID int    `json:"pid"`
	URL string `json:"url"`
}

func writeInstance(path, u string) {
	data, _ := json.Marshal(instanceInfo{PID: os.Getpid(), URL: u})
	os.WriteFile(path, data, 0o600)
}

// runningInstance returns the dashboard URL of an instance that is already
// running with the same data folder, or "".
func runningInstance(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	var inst instanceInfo
	if json.Unmarshal(data, &inst) != nil || inst.URL == "" {
		return ""
	}
	u, err := url.Parse(inst.URL)
	if err != nil || u.Hostname() != "127.0.0.1" {
		return ""
	}
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get("http://" + u.Host + "/api/ping")
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	var pong struct {
		App string `json:"app"`
	}
	if json.NewDecoder(io.LimitReader(resp.Body, 4096)).Decode(&pong) != nil || pong.App != web.AppID {
		return ""
	}
	return inst.URL
}

func resetProxy(dataDir string) {
	m := sysproxy.NewManager(filepath.Join(dataDir, "system-proxy-backup.json"))
	restored, err := m.Recover()
	if err == nil && !restored {
		var changed bool
		changed, err = sysproxy.ResetIfLocal()
		restored = changed
	}
	switch {
	case errors.Is(err, sysproxy.ErrUnsupported):
		showMessage("PortableVPN", "Nothing to do on this system.", false)
	case err != nil:
		showMessage("PortableVPN", "Could not restore the proxy setting:\n"+err.Error(), true)
	case restored:
		showMessage("PortableVPN", "The Windows proxy setting was restored.\nتمت استعادة إعداد البروكسي في ويندوز.", false)
	default:
		showMessage("PortableVPN", "The Windows proxy setting is fine; nothing was changed.\nإعداد البروكسي سليم ولم يتم تغيير شيء.", false)
	}
}
