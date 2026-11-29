//go:build !windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"sync"
	"syscall"
)

var quitOnce sync.Once

// runApp waits for Ctrl+C, SIGTERM or "Exit" in the dashboard. There is no
// tray icon outside Windows; the dashboard URL is printed instead.
func runApp(a *app) {
	fmt.Printf("PortableVPN %s is running.\nDashboard: %s\nPress Ctrl+C to exit.\n", version, a.ws.URL())
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	select {
	case <-sig:
	case <-a.quitCh:
	}
}

func (a *app) requestQuit() { quitOnce.Do(func() { close(a.quitCh) }) }

func openUI(u string, appWindow bool) { openWith(u) }

func openFolder(dir string) error { return openWith(dir) }

func openWith(target string) error {
	name := "xdg-open"
	if runtime.GOOS == "darwin" {
		name = "open"
	}
	cmd := exec.Command(name, target)
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}

func showMessage(title, text string, isError bool) {
	w := os.Stdout
	if isError {
		w = os.Stderr
	}
	fmt.Fprintf(w, "%s: %s\n", title, text)
}
