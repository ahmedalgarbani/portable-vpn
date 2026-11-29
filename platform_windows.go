//go:build windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"unicode/utf8"

	"fyne.io/systray"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"github.com/ahmedalgarbani/portable-vpn/internal/assets"
	"github.com/ahmedalgarbani/portable-vpn/internal/core"
)

// runApp shows the tray icon and blocks until the user exits. systray calls
// a.shutdown from its window procedure, also when Windows logs off or shuts
// down (WM_ENDSESSION), so the proxy setting is always restored.
func runApp(a *app) {
	systray.Run(a.trayReady, a.shutdown)
}

func (a *app) requestQuit() { systray.Quit() }

type trayText struct {
	open, connect, disconnect, cancel, sysproxy, exit string
	off, connecting, reconnecting, on, noAnswer       string
}

var trayTexts = map[string]trayText{
	"en": {
		open: "Open PortableVPN", connect: "Connect", disconnect: "Disconnect", cancel: "Cancel",
		sysproxy: "Use as Windows proxy", exit: "Exit",
		off: "Disconnected", connecting: "Connecting…", reconnecting: "Reconnecting…", on: "Connected",
		noAnswer: "No answer from the server",
	},
	"ar": {
		open: "فتح PortableVPN", connect: "اتصال", disconnect: "قطع الاتصال", cancel: "إلغاء",
		sysproxy: "استخدامه كبروكسي لويندوز", exit: "خروج",
		off: "غير متصل", connecting: "جارٍ الاتصال…", reconnecting: "جارٍ إعادة الاتصال…", on: "متصل",
		noAnswer: "لا يوجد رد من الخادم",
	},
}

func (a *app) trayReady() {
	systray.SetIcon(assets.TrayOff)
	systray.SetTitle("PortableVPN")
	systray.SetTooltip("PortableVPN")
	mOpen := systray.AddMenuItem("Open PortableVPN", "")
	systray.AddSeparator()
	mStatus := systray.AddMenuItem("Disconnected", "")
	mStatus.Disable()
	mToggle := systray.AddMenuItem("Connect", "")
	mProxy := systray.AddMenuItemCheckbox("Use as Windows proxy", "", a.m.Settings().SystemProxy)
	systray.AddSeparator()
	mQuit := systray.AddMenuItem("Exit", "")
	systray.SetOnTapped(func() { go a.openDashboard() })

	var last struct {
		icon, tip, status, toggle, lang string
		proxy                           int
	}
	update := func() {
		st := a.m.Status()
		set := a.m.Settings()
		lang := uiLanguage(set.Language)
		tx := trayTexts[lang]
		var (
			icon    []byte
			iconKey string
			state   string
			toggle  string
		)
		switch {
		case st.State == core.StateConnected && st.Healthy:
			icon, iconKey, state, toggle = assets.TrayOn, "on", tx.on, tx.disconnect
		case st.State == core.StateConnected:
			icon, iconKey, state, toggle = assets.TrayWarn, "warn", tx.noAnswer, tx.disconnect
		case st.State == core.StateConnecting:
			icon, iconKey, state, toggle = assets.TrayBusy, "busy", tx.connecting, tx.cancel
			if st.Reconnecting {
				state = tx.reconnecting
			}
		default:
			icon, iconKey, state, toggle = assets.TrayOff, "off", tx.off, tx.connect
		}
		line := state
		if st.Server != nil && st.State != core.StateDisconnected {
			line += ": " + st.Server.Name
		}
		tip := truncateRunes("PortableVPN — "+line, 120)
		if iconKey != last.icon {
			systray.SetIcon(icon)
			last.icon = iconKey
		}
		if tip != last.tip {
			systray.SetTooltip(tip)
			last.tip = tip
		}
		if line != last.status {
			mStatus.SetTitle(line)
			last.status = line
		}
		if toggle != last.toggle {
			mToggle.SetTitle(toggle)
			last.toggle = toggle
		}
		if lang != last.lang {
			mOpen.SetTitle(tx.open)
			mProxy.SetTitle(tx.sysproxy)
			mQuit.SetTitle(tx.exit)
			last.lang = lang
		}
		want := 1
		if set.SystemProxy {
			want = 2
		}
		if want != last.proxy {
			if set.SystemProxy {
				mProxy.Check()
			} else {
				mProxy.Uncheck()
			}
			last.proxy = want
		}
	}
	update()

	changes, _ := a.m.Subscribe()
	go func() {
		for {
			select {
			case <-changes:
				update()
			case <-mOpen.ClickedCh:
				go a.openDashboard()
			case <-mToggle.ClickedCh:
				if a.m.Status().State == core.StateDisconnected {
					if err := a.m.Connect(""); err != nil {
						go a.openDashboard() // nothing to connect to: show the import help
					}
				} else {
					a.m.Disconnect()
				}
			case <-mProxy.ClickedCh:
				s := a.m.Settings()
				s.SystemProxy = !s.SystemProxy
				a.m.UpdateSettings(s)
			case <-mQuit.ClickedCh:
				systray.Quit()
				return
			}
		}
	}()
}

func truncateRunes(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	r := []rune(s)
	return string(r[:n-1]) + "…"
}

var (
	detectedLangOnce sync.Once
	detectedLang     = "en"
)

// uiLanguage returns "ar" or "en": the setting, or the Windows display language.
func uiLanguage(setting string) string {
	if setting == "ar" || setting == "en" {
		return setting
	}
	detectedLangOnce.Do(func() {
		langs, err := windows.GetUserPreferredUILanguages(windows.MUI_LANGUAGE_NAME)
		if err == nil && len(langs) > 0 && strings.HasPrefix(strings.ToLower(langs[0]), "ar") {
			detectedLang = "ar"
		}
	})
	return detectedLang
}

// openUI shows the dashboard: in a chromeless Edge/Chrome "app" window when
// possible (it looks like a normal program window), otherwise in the
// default browser.
func openUI(u string, appWindow bool) {
	if appWindow {
		if exe := findAppBrowser(); exe != "" {
			cmd := exec.Command(exe, "--app="+u, "--window-size=1040,800")
			if err := cmd.Start(); err == nil {
				go cmd.Wait()
				return
			}
		}
	}
	shellOpen(u)
}

func shellOpen(target string) error {
	verb, _ := windows.UTF16PtrFromString("open")
	file, err := windows.UTF16PtrFromString(target)
	if err != nil {
		return err
	}
	return windows.ShellExecute(0, verb, file, nil, nil, windows.SW_SHOWNORMAL)
}

func findAppBrowser() string {
	for _, name := range []string{"msedge.exe", "chrome.exe"} {
		for _, root := range []registry.Key{registry.CURRENT_USER, registry.LOCAL_MACHINE} {
			k, err := registry.OpenKey(root, `SOFTWARE\Microsoft\Windows\CurrentVersion\App Paths\`+name, registry.QUERY_VALUE)
			if err != nil {
				continue
			}
			p, _, err := k.GetStringValue("")
			k.Close()
			p = strings.Trim(strings.TrimSpace(p), `"`)
			if err == nil && fileExists(p) {
				return p
			}
		}
	}
	var candidates []string
	for _, env := range []string{"ProgramFiles(x86)", "ProgramFiles", "LOCALAPPDATA"} {
		if base := os.Getenv(env); base != "" {
			candidates = append(candidates,
				filepath.Join(base, `Microsoft\Edge\Application\msedge.exe`),
				filepath.Join(base, `Google\Chrome\Application\chrome.exe`))
		}
	}
	for _, c := range candidates {
		if fileExists(c) {
			return c
		}
	}
	return ""
}

func fileExists(p string) bool {
	if p == "" {
		return false
	}
	fi, err := os.Stat(p)
	return err == nil && !fi.IsDir()
}

func openFolder(dir string) error {
	explorer := "explorer.exe"
	if win := os.Getenv("WINDIR"); win != "" {
		explorer = filepath.Join(win, "explorer.exe")
	}
	cmd := exec.Command(explorer, dir)
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait() // explorer's exit code means nothing
	return nil
}

func showMessage(title, text string, isError bool) {
	flags := uint32(windows.MB_OK | windows.MB_ICONINFORMATION | windows.MB_SETFOREGROUND)
	if isError {
		flags = windows.MB_OK | windows.MB_ICONERROR | windows.MB_SETFOREGROUND
	}
	t, _ := windows.UTF16PtrFromString(title)
	m, _ := windows.UTF16PtrFromString(text)
	windows.MessageBox(0, m, t, flags)
}
