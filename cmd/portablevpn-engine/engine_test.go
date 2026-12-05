package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/ahmedalgarbani/portable-vpn/internal/testwg"
)

// The test runs the real engine as a child process (this test binary
// re-executed), exactly as the editor extension does.
func TestMain(m *testing.M) {
	if os.Getenv("PORTABLEVPN_ENGINE_CHILD") == "1" {
		os.Args = append([]string{"portablevpn-engine"}, os.Args[1:]...)
		os.Exit(run())
	}
	os.Exit(m.Run())
}

func startEngine(t *testing.T, args ...string) *exec.Cmd {
	t.Helper()
	cmd := exec.Command(os.Args[0], args...)
	cmd.Env = append(os.Environ(), "PORTABLEVPN_ENGINE_CHILD=1")
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	return cmd
}

func freePort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port
}

type ctl struct {
	t      *testing.T
	conn   net.Conn
	r      *bufio.Reader
	nextID int
	status map[string]any
}

func dial(t *testing.T, infoPath string) *ctl {
	t.Helper()
	var info engineInfo
	deadline := time.Now().Add(15 * time.Second)
	for {
		var ok bool
		if info, ok = readInfo(infoPath); ok {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("engine.json did not appear")
		}
		time.Sleep(50 * time.Millisecond)
	}
	conn, err := net.Dial("tcp", info.Control)
	if err != nil {
		t.Fatal(err)
	}
	c := &ctl{t: t, conn: conn, r: bufio.NewReader(conn)}
	json.NewEncoder(conn).Encode(map[string]string{"token": info.Token})
	if ev := c.read(); ev["event"] != "hello" {
		t.Fatalf("expected hello, got %v", ev)
	}
	return c
}

func (c *ctl) read() map[string]any {
	c.t.Helper()
	c.conn.SetReadDeadline(time.Now().Add(20 * time.Second))
	line, err := c.r.ReadBytes('\n')
	if err != nil {
		c.t.Fatalf("read: %v", err)
	}
	var v map[string]any
	if err := json.Unmarshal(line, &v); err != nil {
		c.t.Fatal(err)
	}
	if v["event"] == "status" {
		c.status = v["status"].(map[string]any)
	}
	return v
}

// call sends a command and returns its reply, skipping events.
func (c *ctl) call(cmd string, fields map[string]any) map[string]any {
	c.t.Helper()
	c.nextID++
	req := map[string]any{"id": c.nextID, "cmd": cmd}
	for k, v := range fields {
		req[k] = v
	}
	json.NewEncoder(c.conn).Encode(req)
	for {
		v := c.read()
		if id, ok := v["id"].(float64); ok && int(id) == c.nextID {
			return v
		}
	}
}

func (c *ctl) waitState(want string) {
	c.t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		if c.status != nil && c.status["state"] == want {
			return
		}
		c.read()
	}
	c.t.Fatalf("state never became %q (last %v)", want, c.status)
}

func getThrough(proxyAddr, target string) (int, string, error) {
	pu, _ := url.Parse("http://" + proxyAddr)
	hc := &http.Client{Transport: &http.Transport{Proxy: http.ProxyURL(pu)}, Timeout: 15 * time.Second}
	resp, err := hc.Get(target)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b), nil
}

func TestEngine(t *testing.T) {
	srv, err := testwg.Start(testwg.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()

	data := t.TempDir()
	infoPath := filepath.Join(data, "engine.json")
	port := freePort(t)
	proxyAddr := "127.0.0.1:" + strconv.Itoa(port)
	cmd := startEngine(t, "-data", data, "-port", strconv.Itoa(port), "-linger", "1s")
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	defer cmd.Process.Kill()

	c := dial(t, infoPath)

	// A second engine for the same folder refuses to start.
	second := startEngine(t, "-data", data, "-port", strconv.Itoa(freePort(t)))
	var ee *exec.ExitError
	if err := second.Wait(); !errors.As(err, &ee) || ee.ExitCode() != exitRunning {
		t.Fatalf("second engine: %v", err)
	}
	// An engine whose port is taken says so.
	other := t.TempDir()
	busy := startEngine(t, "-data", other, "-port", strconv.Itoa(port))
	if err := busy.Wait(); !errors.As(err, &ee) || ee.ExitCode() != exitPortBusy {
		t.Fatalf("busy port: %v", err)
	}
	if b, _ := os.ReadFile(filepath.Join(other, "engine-error.txt")); len(b) == 0 || b[0] != '3' {
		t.Fatalf("engine-error.txt: %q", b)
	}

	r := c.call("import", map[string]any{"name": "NL-FREE#1.conf", "data": srv.ClientConfig("NL-FREE#1")})
	if r["ok"] != true {
		t.Fatalf("import: %v", r)
	}
	id := r["result"].(map[string]any)["id"].(string)
	if r := c.call("import", map[string]any{"name": "bad.conf", "data": "hello"}); r["ok"] != false {
		t.Fatalf("bad import accepted: %v", r)
	}

	if r := c.call("connect", map[string]any{"server": id}); r["ok"] != true {
		t.Fatalf("connect: %v", r)
	}
	c.waitState("connected")
	code, body, err := getThrough(proxyAddr, "http://test.example/")
	if err != nil || body != testwg.Greeting {
		t.Fatalf("through the tunnel: %d %q %v", code, body, err)
	}

	// Switched off by the user: the proxy goes direct (test.example does
	// not exist outside the tunnel, so the direct attempt fails with 502,
	// not with the 503 "not connected" of the kill switch).
	c.call("disconnect", nil)
	c.waitState("disconnected")
	if code, _, _ := getThrough(proxyAddr, "http://test.example/"); code == http.StatusServiceUnavailable || code == 200 {
		t.Fatalf("direct mode: status %d", code)
	}
	// Kill switch: blocked.
	if r := c.call("settings", map[string]any{"settings": map[string]any{"kill_switch": true}}); r["ok"] != true {
		t.Fatalf("settings: %v", r)
	}
	if code, _, _ := getThrough(proxyAddr, "http://test.example/"); code != http.StatusServiceUnavailable {
		t.Fatalf("kill switch: status %d", code)
	}

	// The last window leaves: the engine stops after the linger time.
	if r := c.call("release", nil); r["ok"] != true || r["result"].(map[string]any)["others"].(float64) != 0 {
		t.Fatalf("release: %v", r)
	}
	select {
	case err := <-exited:
		if err != nil {
			t.Fatalf("engine exit: %v", err)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("engine did not stop after the last window")
	}
	if _, err := os.Stat(infoPath); !os.IsNotExist(err) {
		t.Fatal("engine.json left behind")
	}
}

func TestEngineRejectsWrongToken(t *testing.T) {
	data := t.TempDir()
	cmd := startEngine(t, "-data", data, "-port", strconv.Itoa(freePort(t)), "-linger", "30s")
	defer cmd.Process.Kill()
	c := dial(t, filepath.Join(data, "engine.json")) // keeps the engine alive
	defer c.conn.Close()
	info, _ := readInfo(filepath.Join(data, "engine.json"))
	conn, err := net.Dial("tcp", info.Control)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	json.NewEncoder(conn).Encode(map[string]string{"token": "wrong"})
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	if n, err := conn.Read(make([]byte, 64)); err == nil {
		t.Fatalf("engine answered a wrong token (%d bytes)", n)
	}
	if !pingEngine(info) {
		t.Fatal("ping with the right token failed")
	}
}
