package core

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ahmedalgarbani/portable-vpn/internal/wgconf"
)

const maxConfigSize = 64 << 10

// ServerEntry describes one configuration file.
type ServerEntry struct {
	ID    string `json:"id"`   // file name inside the configs folder
	Kind  string `json:"kind"` // "wireguard", "openvpn" or "invalid"
	Error string `json:"error,omitempty"`
	wgconf.ServerInfo
	Endpoint string    `json:"endpoint,omitempty"`
	IPv6     bool      `json:"ipv6"`
	ModTime  time.Time `json:"mod_time"`
}

type store struct {
	dir string
}

func (s *store) list() []ServerEntry {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return nil
	}
	var out []ServerEntry
	for _, de := range entries {
		if de.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(de.Name()))
		if ext != ".conf" && ext != ".ovpn" {
			continue
		}
		_, e, _ := s.load(de.Name())
		out = append(out, e)
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if (a.Kind == "wireguard") != (b.Kind == "wireguard") {
			return a.Kind == "wireguard"
		}
		if a.Country != b.Country {
			if a.Country == "" || b.Country == "" {
				return b.Country == ""
			}
			return a.Country < b.Country
		}
		if a.SecureCore != b.SecureCore {
			return !a.SecureCore
		}
		if a.Number != b.Number {
			return a.Number < b.Number
		}
		return strings.ToLower(a.Name) < strings.ToLower(b.Name)
	})
	return out
}

func validID(id string) bool {
	return id != "" && id != "." && id != ".." && filepath.Base(id) == id &&
		!strings.ContainsAny(id, `/\:`) && len(id) < 256
}

// load reads and parses one file. The entry is filled in even on error.
func (s *store) load(id string) (*wgconf.Config, ServerEntry, error) {
	e := ServerEntry{ID: id, Kind: "invalid"}
	e.Name = strings.TrimSuffix(id, filepath.Ext(id))
	if !validID(id) {
		e.Error = "invalid file name"
		return nil, e, errors.New(e.Error)
	}
	path := filepath.Join(s.dir, id)
	f, err := os.Open(path)
	if err != nil {
		e.Error = err.Error()
		return nil, e, err
	}
	defer f.Close()
	if fi, err := f.Stat(); err == nil {
		e.ModTime = fi.ModTime()
	}
	data, err := io.ReadAll(io.LimitReader(f, maxConfigSize+1))
	if err != nil {
		e.Error = err.Error()
		return nil, e, err
	}
	if len(data) > maxConfigSize {
		e.Error = "file is too large to be a VPN configuration"
		return nil, e, errors.New(e.Error)
	}
	if wgconf.Detect(data) == wgconf.KindOpenVPN || strings.EqualFold(filepath.Ext(id), ".ovpn") {
		e.Kind = "openvpn"
		e.Error = wgconf.ErrOpenVPN.Error()
		return nil, e, wgconf.ErrOpenVPN
	}
	cfg, err := wgconf.Parse(data)
	if err != nil {
		e.Error = err.Error()
		return nil, e, err
	}
	e.Kind = "wireguard"
	e.ServerInfo = wgconf.Describe(cfg, id)
	e.Endpoint = cfg.Peers[0].Endpoint
	e.IPv6 = cfg.HasIPv6()
	return cfg, e, nil
}

// importFile validates data and stores it under a safe file name.
func (s *store) importFile(name string, data []byte) (ServerEntry, error) {
	if len(data) > maxConfigSize {
		return ServerEntry{}, errors.New("file is too large to be a VPN configuration")
	}
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	if wgconf.Detect(data) == wgconf.KindOpenVPN {
		return ServerEntry{}, wgconf.ErrOpenVPN
	}
	cfg, err := wgconf.Parse(data)
	if err != nil {
		return ServerEntry{}, err
	}
	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return ServerEntry{}, err
	}
	base := sanitizeFileName(name)
	if strings.EqualFold(base, ".conf") || base == "" {
		base = safeStem(wgconf.Describe(cfg, "server.conf").Name) + ".conf"
	}
	stem := strings.TrimSuffix(base, ".conf")
	candidate := base
	for i := 2; ; i++ {
		path := filepath.Join(s.dir, candidate)
		existing, err := os.ReadFile(path)
		if os.IsNotExist(err) {
			break
		}
		if err == nil && bytes.Equal(bytes.TrimPrefix(existing, []byte("\xef\xbb\xbf")), data) {
			_, e, err := s.load(candidate) // the same file was imported before
			return e, err
		}
		if i > 999 {
			return ServerEntry{}, errors.New("too many files with the same name")
		}
		candidate = fmt.Sprintf("%s (%d).conf", stem, i)
	}
	path := filepath.Join(s.dir, candidate)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return ServerEntry{}, err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return ServerEntry{}, err
	}
	_, e, err := s.load(candidate)
	return e, err
}

func (s *store) remove(id string) error {
	if !validID(id) {
		return errors.New("invalid file name")
	}
	return os.Remove(filepath.Join(s.dir, id))
}

var reservedNames = map[string]bool{
	"CON": true, "PRN": true, "AUX": true, "NUL": true,
	"COM1": true, "COM2": true, "COM3": true, "COM4": true, "COM5": true, "COM6": true, "COM7": true, "COM8": true, "COM9": true,
	"LPT1": true, "LPT2": true, "LPT3": true, "LPT4": true, "LPT5": true, "LPT6": true, "LPT7": true, "LPT8": true, "LPT9": true,
}

// sanitizeFileName turns an uploaded file name into a safe "<name>.conf".
func sanitizeFileName(name string) string {
	name = strings.ReplaceAll(name, `\`, "/")
	name = filepath.Base(name)
	stem := strings.TrimSuffix(name, filepath.Ext(name))
	stem = safeStem(stem)
	if stem == "" {
		return ""
	}
	return stem + ".conf"
}

func safeStem(stem string) string {
	var b strings.Builder
	for _, r := range stem {
		switch {
		case r < 32 || r == 0x7f || strings.ContainsRune(`<>:"/\|?*#%`, r):
			b.WriteRune('-')
		default:
			b.WriteRune(r)
		}
	}
	out := strings.Trim(strings.TrimSpace(b.String()), ". ")
	for utf8.RuneCountInString(out) > 80 {
		_, size := utf8.DecodeLastRuneInString(out)
		out = out[:len(out)-size]
	}
	if reservedNames[strings.ToUpper(out)] {
		out = "_" + out
	}
	return out
}
