package core

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// LogLine is one entry of the in-memory log shown in the dashboard.
type LogLine struct {
	Seq   int       `json:"seq"`
	Time  time.Time `json:"time"`
	Level string    `json:"level"` // "info", "warn", "error", "debug"
	Text  string    `json:"text"`
}

// Logger keeps the last lines in memory and appends everything to a file.
type Logger struct {
	mu      sync.Mutex
	lines   []LogLine
	next    int
	max     int
	file    *os.File
	path    string
	written int64
	debug   bool
	notify  func()
}

const maxLogFile = 1 << 20

func newLogger(path string, max int) *Logger {
	l := &Logger{max: max, path: path}
	if path != "" {
		os.MkdirAll(filepath.Dir(path), 0o755)
		if fi, err := os.Stat(path); err == nil && fi.Size() > maxLogFile {
			os.Rename(path, path+".old")
		}
		if f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600); err == nil {
			l.file = f
			if fi, err := f.Stat(); err == nil {
				l.written = fi.Size()
			}
		}
	}
	return l
}

// SetDebug enables or disables debug lines.
func (l *Logger) SetDebug(on bool) {
	l.mu.Lock()
	l.debug = on
	l.mu.Unlock()
}

func (l *Logger) add(level, format string, args ...any) {
	text := strings.TrimRight(fmt.Sprintf(format, args...), "\n")
	l.mu.Lock()
	if level == "debug" && !l.debug {
		l.mu.Unlock()
		return
	}
	now := time.Now()
	l.next++
	l.lines = append(l.lines, LogLine{Seq: l.next, Time: now, Level: level, Text: text})
	if len(l.lines) > l.max {
		l.lines = append(l.lines[:0:0], l.lines[len(l.lines)-l.max:]...)
	}
	if l.file != nil {
		n, _ := fmt.Fprintf(l.file, "%s [%s] %s\n", now.Format("2006-01-02 15:04:05"), level, text)
		l.written += int64(n)
		if l.written > maxLogFile {
			l.file.Close()
			os.Rename(l.path, l.path+".old")
			l.file, _ = os.OpenFile(l.path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
			l.written = 0
		}
	}
	notify := l.notify
	l.mu.Unlock()
	if notify != nil && level != "debug" {
		notify()
	}
}

// Infof logs an informational message.
func (l *Logger) Infof(format string, args ...any) { l.add("info", format, args...) }

// Warnf logs a warning.
func (l *Logger) Warnf(format string, args ...any) { l.add("warn", format, args...) }

// Errorf logs an error.
func (l *Logger) Errorf(format string, args ...any) { l.add("error", format, args...) }

// Debugf logs a debug message (only when debug logging is enabled).
func (l *Logger) Debugf(format string, args ...any) { l.add("debug", format, args...) }

// Since returns the lines with Seq > since.
func (l *Logger) Since(since int) []LogLine {
	l.mu.Lock()
	defer l.mu.Unlock()
	var out []LogLine
	for _, ln := range l.lines {
		if ln.Seq > since {
			out = append(out, ln)
		}
	}
	return out
}

// Close closes the log file.
func (l *Logger) Close() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.file != nil {
		l.file.Close()
		l.file = nil
	}
}
