package core

import (
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ahmedalgarbani/portable-vpn/internal/testwg"
)

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestManagerLifecycle(t *testing.T) {
	srv, err := testwg.Start(testwg.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()

	dir := t.TempDir()
	m, err := New(Options{DataDir: filepath.Join(dir, "data"), ConfigDir: filepath.Join(dir, "configs"), Version: "test"})
	if err != nil {
		t.Fatal(err)
	}
	s := m.Settings()
	s.ProxyPort = 0 + 39000 + os.Getpid()%2000
	if err := m.UpdateSettings(s); err != nil {
		t.Fatal(err)
	}
	m.Start()
	defer m.Shutdown()
	if m.ProxyAddr() == "" {
		t.Fatal("proxy did not start")
	}

	// Import: OpenVPN files are refused, WireGuard files accepted.
	if _, err := m.Import("x.ovpn", []byte("client\ndev tun\nremote 1.2.3.4 1194\n<ca>\n</ca>\n")); err == nil {
		t.Fatal("expected .ovpn to be refused")
	}
	e, err := m.Import(`C:\Users\me\Downloads\NL-FREE#1.conf`, []byte(srv.ClientConfig("NL-FREE#1")))
	if err != nil {
		t.Fatal(err)
	}
	if e.ID != "NL-FREE-1.conf" || e.Name != "NL-FREE#1" || e.Country != "NL" {
		t.Fatalf("entry %+v", e)
	}
	again, err := m.Import("NL-FREE#1.conf", []byte(srv.ClientConfig("NL-FREE#1")))
	if err != nil || again.ID != e.ID {
		t.Fatalf("re-import should reuse the file: %+v %v", again, err)
	}
	if list := m.Servers(); len(list) != 1 {
		t.Fatalf("servers %+v", list)
	}

	sub, unsub := m.Subscribe()
	defer unsub()
	if err := m.Connect(e.ID); err != nil {
		t.Fatal(err)
	}
	select {
	case <-sub:
	case <-time.After(5 * time.Second):
		t.Fatal("no notification")
	}
	waitFor(t, "connected", func() bool { return m.Status().State == StateConnected })
	st := m.Status()
	if st.Server == nil || st.Server.ID != e.ID || st.Endpoint == "" || !st.Healthy {
		t.Fatalf("status %+v", st)
	}

	// Use the proxy.
	pu, _ := url.Parse("http://" + m.ProxyAddr())
	c := &http.Client{Transport: &http.Transport{Proxy: http.ProxyURL(pu)}, Timeout: 10 * time.Second}
	resp, err := c.Get("http://test.example/")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if string(b) != testwg.Greeting {
		t.Fatalf("body %q", b)
	}
	// The IP check has no internet inside the test tunnel: it must fail cleanly.
	waitFor(t, "ip check", func() bool { s := m.Status().IPState; return s == "failed" || s == "done" })

	// Moving the proxy port while connected keeps things working.
	s = m.Settings()
	s.ProxyPort++
	if err := m.UpdateSettings(s); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "proxy moved", func() bool { return strings.HasSuffix(m.ProxyAddr(), ":"+strconv.Itoa(s.ProxyPort)) })
	pu, _ = url.Parse("http://" + m.ProxyAddr())
	c = &http.Client{Transport: &http.Transport{Proxy: http.ProxyURL(pu)}, Timeout: 10 * time.Second}
	resp, err = c.Get("http://test.example/")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()

	m.Disconnect()
	if st := m.Status(); st.State != StateDisconnected {
		t.Fatalf("state %s", st.State)
	}
	resp, err = c.Get("http://test.example/")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 while disconnected, got %d", resp.StatusCode)
	}

	// Settings survive a restart.
	if got := m.Settings().LastServer; got != e.ID {
		t.Fatalf("last server %q", got)
	}
	if err := m.Delete(e.ID); err != nil {
		t.Fatal(err)
	}
	if list := m.Servers(); len(list) != 0 {
		t.Fatalf("servers after delete %+v", list)
	}
}

func TestManagerConnectFailure(t *testing.T) {
	srv, err := testwg.Start(testwg.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	dir := t.TempDir()
	m, err := New(Options{DataDir: filepath.Join(dir, "d"), ConfigDir: filepath.Join(dir, "c"), Version: "test"})
	if err != nil {
		t.Fatal(err)
	}
	s := m.Settings()
	s.ProxyPort = 41000 + os.Getpid()%2000
	s.PortMode = "file"
	m.UpdateSettings(s)
	m.opts.TunnelOptions.FirstTimeout = time.Second
	m.Start()
	defer m.Shutdown()
	// A config whose server key is wrong never gets an answer.
	conf := strings.Replace(srv.ClientConfig("X#1"), srv.ServerPublic.Base64(), "xTIBA5rboUvnH4htodjb6e697QjLERt1NAB4mZqp8Dg=", 1)
	e, err := m.Import("bad.conf", []byte(conf))
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Connect(e.ID); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "failure", func() bool { st := m.Status(); return st.State == StateDisconnected && st.ErrorCode != "" })
	if st := m.Status(); st.ErrorCode != "no_handshake" {
		t.Fatalf("status %+v", st)
	}
	// Disconnect while connecting cancels the attempt.
	m.opts.TunnelOptions.FirstTimeout = 30 * time.Second
	m.Connect(e.ID)
	time.Sleep(200 * time.Millisecond)
	m.Disconnect()
	time.Sleep(200 * time.Millisecond)
	if st := m.Status(); st.State != StateDisconnected || st.ErrorCode != "" {
		t.Fatalf("status %+v", st)
	}
}

func TestSanitizeFileName(t *testing.T) {
	cases := map[string]string{
		`C:\x\NL-FREE#1.conf`:    "NL-FREE-1.conf",
		"../../etc/passwd":       "passwd.conf",
		"CON.conf":               "_CON.conf",
		"  my server .conf":      "my server.conf",
		"wg<>:\"|?*.conf":        "wg-------.conf",
		"صربيا.conf":             "صربيا.conf",
		".conf":                  "",
		strings.Repeat("a", 200): strings.Repeat("a", 80) + ".conf",
	}
	for in, want := range cases {
		if got := sanitizeFileName(in); got != want {
			t.Errorf("%q: got %q want %q", in, got, want)
		}
	}
}
