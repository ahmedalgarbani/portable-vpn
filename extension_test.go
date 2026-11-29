package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestExtensionFiles checks the browser extension in extension/ for the
// mistakes a browser would only report at load time: files referenced by a
// manifest that do not exist and translation keys that are missing.
func TestExtensionFiles(t *testing.T) {
	const dir = "extension"
	loadLocale := func(lang string) map[string]any {
		var m map[string]any
		data, err := os.ReadFile(filepath.Join(dir, "_locales", lang, "messages.json"))
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(data, &m); err != nil {
			t.Fatalf("%s messages.json: %v", lang, err)
		}
		return m
	}
	en, ar := loadLocale("en"), loadLocale("ar")
	for k := range en {
		if _, ok := ar[k]; !ok {
			t.Errorf("Arabic translation missing %q", k)
		}
	}
	for k := range ar {
		if _, ok := en[k]; !ok {
			t.Errorf("English translation missing %q", k)
		}
	}
	exists := func(rel, from string) {
		if _, err := os.Stat(filepath.Join(dir, rel)); err != nil {
			t.Errorf("%s references missing file %s", from, rel)
		}
	}
	msgRef := regexp.MustCompile(`__MSG_([A-Za-z0-9_]+)__`)

	for _, name := range []string{"manifest.chrome.json", "manifest.firefox.json"} {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		var m struct {
			ManifestVersion int               `json:"manifest_version"`
			Name            string            `json:"name"`
			Description     string            `json:"description"`
			Version         string            `json:"version"`
			DefaultLocale   string            `json:"default_locale"`
			Icons           map[string]string `json:"icons"`
			Action          struct {
				DefaultPopup string            `json:"default_popup"`
				DefaultIcon  map[string]string `json:"default_icon"`
			} `json:"action"`
			Background struct {
				ServiceWorker string   `json:"service_worker"`
				Scripts       []string `json:"scripts"`
			} `json:"background"`
			Permissions     []string `json:"permissions"`
			HostPermissions []string `json:"host_permissions"`
		}
		if err := json.Unmarshal(data, &m); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if m.ManifestVersion != 3 || m.DefaultLocale != "en" || !regexp.MustCompile(`^\d+(\.\d+){0,3}$`).MatchString(m.Version) {
			t.Errorf("%s: bad manifest_version/default_locale/version", name)
		}
		for _, s := range []string{m.Name, m.Description} {
			for _, mm := range msgRef.FindAllStringSubmatch(s, -1) {
				if _, ok := en[mm[1]]; !ok {
					t.Errorf("%s uses missing message %s", name, mm[1])
				}
			}
		}
		for _, f := range m.Icons {
			exists(f, name)
		}
		for _, f := range m.Action.DefaultIcon {
			exists(f, name)
		}
		exists(m.Action.DefaultPopup, name)
		if m.Background.ServiceWorker != "" {
			exists(m.Background.ServiceWorker, name)
		}
		for _, f := range m.Background.Scripts {
			exists(f, name)
		}
		if m.Background.ServiceWorker == "" && len(m.Background.Scripts) == 0 {
			t.Errorf("%s has no background script", name)
		}
		for _, p := range []string{"proxy", "privacy", "storage", "alarms"} {
			if !strings.Contains(strings.Join(m.Permissions, ","), p) {
				t.Errorf("%s lacks permission %s", name, p)
			}
		}
		if len(m.HostPermissions) == 0 {
			t.Errorf("%s has no host permission for the PortableVPN API", name)
		}
	}

	// Message keys used by the scripts and the popup.
	used := map[string]bool{}
	for _, f := range []string{"popup.js", "background.js", "common.js"} {
		data, err := os.ReadFile(filepath.Join(dir, f))
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range regexp.MustCompile(`msg\('([A-Za-z0-9_]+)'\)`).FindAllStringSubmatch(string(data), -1) {
			used[m[1]] = true
		}
		for _, m := range regexp.MustCompile(`: '(chip[A-Za-z]+)'`).FindAllStringSubmatch(string(data), -1) {
			used[m[1]] = true
		}
	}
	html, err := os.ReadFile(filepath.Join(dir, "popup.html"))
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range regexp.MustCompile(`data-msg="([A-Za-z0-9_]+)"`).FindAllStringSubmatch(string(html), -1) {
		used[m[1]] = true
	}
	for _, m := range regexp.MustCompile(`(?:src|href)="([^"]+)"`).FindAllStringSubmatch(string(html), -1) {
		exists(m[1], "popup.html")
	}
	if len(used) < 20 {
		t.Fatalf("found only %d message keys; the check is broken", len(used))
	}
	for k := range used {
		if _, ok := en[k]; !ok {
			t.Errorf("message %q is used but not translated", k)
		}
	}
}
