package web

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/ahmedalgarbani/portable-vpn/internal/core"
)

func newServer(t *testing.T) *Server {
	t.Helper()
	dir := t.TempDir()
	m, err := core.New(core.Options{DataDir: filepath.Join(dir, "d"), ConfigDir: filepath.Join(dir, "c"), Version: "test"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(m.Shutdown)
	s, err := Listen(m, 0, Hooks{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func do(t *testing.T, method, u string, hdr map[string]string, body string) (int, string) {
	t.Helper()
	req, _ := http.NewRequest(method, u, strings.NewReader(body))
	for k, v := range hdr {
		if k == "Host" {
			req.Host = v
		} else {
			req.Header.Set(k, v)
		}
	}
	tr := &http.Transport{Proxy: nil}
	resp, err := (&http.Client{Transport: tr}).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

func TestDashboardSecurity(t *testing.T) {
	s := newServer(t)
	u, _ := url.Parse(s.URL())
	base := "http://" + u.Host

	if code, _ := do(t, "GET", base+"/", nil, ""); code != 403 {
		t.Fatalf("index without key: %d", code)
	}
	if code, _ := do(t, "GET", base+"/?k=nope", nil, ""); code != 403 {
		t.Fatalf("index with wrong key: %d", code)
	}
	if code, _ := do(t, "GET", s.URL(), map[string]string{"Host": "attacker.example:80"}, ""); code != 403 {
		t.Fatalf("foreign Host header: %d", code)
	}
	code, page := do(t, "GET", s.URL(), nil, "")
	if code != 200 {
		t.Fatalf("index: %d", code)
	}
	m := regexp.MustCompile(`name="pvpn-token" content="([0-9a-f]+)"`).FindStringSubmatch(page)
	if m == nil || m[1] != s.token {
		t.Fatal("token not embedded in the page")
	}
	tok := map[string]string{"X-PVPN-Token": s.token}

	if code, _ := do(t, "GET", base+"/api/status", nil, ""); code != 403 {
		t.Fatalf("API without token: %d", code)
	}
	if code, _ := do(t, "GET", base+"/api/status", map[string]string{"X-PVPN-Token": "x"}, ""); code != 403 {
		t.Fatalf("API with wrong token: %d", code)
	}
	if code, _ := do(t, "POST", base+"/api/disconnect", map[string]string{"X-PVPN-Token": s.token, "Origin": "https://attacker.example"}, ""); code != 403 {
		t.Fatalf("cross-origin request: %d", code)
	}
	code, body := do(t, "GET", base+"/api/status", tok, "")
	if code != 200 {
		t.Fatalf("status: %d %s", code, body)
	}
	var st core.Status
	if err := json.Unmarshal([]byte(body), &st); err != nil || st.State != core.StateDisconnected {
		t.Fatalf("status %q %v", body, err)
	}
	if code, body := do(t, "GET", base+"/api/ping", nil, ""); code != 200 || !strings.Contains(body, AppID) {
		t.Fatalf("ping: %d %s", code, body)
	}
	// Static assets are public (they contain no secrets).
	for _, a := range []string{"app.js", "style.css", "icon.svg"} {
		if code, _ := do(t, "GET", base+"/assets/"+a, nil, ""); code != 200 {
			t.Fatalf("asset %s: %d", a, code)
		}
	}
	if code, _ := do(t, "GET", base+"/assets/index.html", nil, ""); code != 404 {
		t.Fatalf("index.html via assets must not leak the template: %d", code)
	}
	// Import validation goes through the API.
	code, body = do(t, "POST", base+"/api/servers", tok, `{"name":"a.ovpn","content":"client\nremote 1.2.3.4 1194\ndev tun\n"}`)
	if code != 400 || !strings.Contains(body, `"openvpn"`) {
		t.Fatalf("ovpn import: %d %s", code, body)
	}
	code, body = do(t, "PUT", base+"/api/settings", tok, `{"proxy_port": 70000}`)
	if code != 400 {
		t.Fatalf("invalid settings accepted: %d %s", code, body)
	}
}
