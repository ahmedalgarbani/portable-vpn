// portablevpn-engine is the headless PortableVPN used by the VS Code /
// Antigravity extension. It runs the same user-space WireGuard tunnel and
// local HTTP+SOCKS5 proxy as PortableVPN.exe, without tray icon, dashboard
// or Windows proxy changes.
//
// One engine serves every editor window of the user: it listens for control
// connections on 127.0.0.1 and writes their address and a random token to
// engine.json in the data folder (readable only by the user). Each window
// keeps one connection open and speaks JSON lines over it (see protocol.go).
// When the last window has been gone for a while, the engine exits.
package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"github.com/ahmedalgarbani/portable-vpn/internal/core"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "1.2.0"

// Exit codes the extension understands.
const (
	exitUsage    = 2
	exitPortBusy = 3
	exitRunning  = 4
	exitStartErr = 5
)

func main() {
	os.Exit(run())
}

func run() int {
	fs := flag.NewFlagSet("portablevpn-engine", flag.ContinueOnError)
	dataFlag := fs.String("data", "", "folder for settings, logs and engine.json (required)")
	configsFlag := fs.String("configs", "", "folder with the WireGuard .conf files (default: <data>/configs)")
	portFlag := fs.Int("port", 1090, "port of the local HTTP+SOCKS5 proxy on 127.0.0.1")
	lingerFlag := fs.Duration("linger", 20*time.Second, "keep running this long after the last editor window is gone")
	versionFlag := fs.Bool("version", false, "print the version and exit")
	if err := fs.Parse(os.Args[1:]); err != nil {
		return exitUsage
	}
	if *versionFlag {
		fmt.Println(version)
		return 0
	}
	if *dataFlag == "" || *portFlag < 1 || *portFlag > 65535 {
		fmt.Fprintln(os.Stderr, "portablevpn-engine: -data is required and -port must be 1-65535")
		return exitUsage
	}
	dataDir, err := filepath.Abs(*dataFlag)
	if err != nil {
		return exitUsage
	}
	configDir := *configsFlag
	if configDir == "" {
		configDir = filepath.Join(dataDir, "configs")
	}
	if err := os.MkdirAll(configDir, 0o700); err != nil {
		return fail(dataDir, exitStartErr, err)
	}
	os.Remove(errorFile(dataDir))

	infoPath := filepath.Join(dataDir, "engine.json")
	if info, ok := readInfo(infoPath); ok && pingEngine(info) {
		fmt.Fprintln(os.Stderr, "portablevpn-engine: already running")
		return exitRunning
	}

	m, err := core.New(core.Options{
		DataDir:         dataDir,
		ConfigDir:       configDir,
		Version:         version,
		StrictProxyPort: true,
	})
	if err != nil {
		return fail(dataDir, exitStartErr, err)
	}
	// The extension decides when to connect, and never touches the
	// Windows proxy (it points only the editor at the VPN).
	s := m.Settings()
	s.ProxyPort = *portFlag
	s.SystemProxy = false
	s.AutoConnect = false
	if err := m.UpdateSettings(s); err != nil {
		m.Shutdown()
		return fail(dataDir, exitStartErr, err)
	}
	m.Start()
	if m.ProxyAddr() == "" {
		m.Shutdown()
		return fail(dataDir, exitPortBusy, fmt.Errorf("port %d on 127.0.0.1 is already in use", *portFlag))
	}

	e, err := newEngine(m, infoPath, *lingerFlag)
	if err != nil {
		m.Shutdown()
		return fail(dataDir, exitStartErr, err)
	}
	m.Log().Infof("Engine for the editor extension: proxy %s, control %s", m.ProxyAddr(), e.ln.Addr())

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sig
		e.stop("signal")
	}()
	e.serve() // returns when the engine stops
	return 0
}

func errorFile(dataDir string) string { return filepath.Join(dataDir, "engine-error.txt") }

// fail records why the engine could not start, for the extension to show.
func fail(dataDir string, code int, err error) int {
	fmt.Fprintln(os.Stderr, "portablevpn-engine:", err)
	os.WriteFile(errorFile(dataDir), []byte(strconv.Itoa(code)+"\n"+err.Error()+"\n"), 0o600)
	return code
}
