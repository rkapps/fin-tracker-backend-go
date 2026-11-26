package logger

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/charmbracelet/lipgloss"
)

// consoleHandler prints: 15:04:05 file.go:42  INFO uid8char component  message  key=val key=val
type consoleHandler struct {
	w         io.Writer
	mu        *sync.Mutex
	level     slog.Level
	component string
	uid       string
	attrs     []slog.Attr
	prefix    string // group prefix, e.g. "req."
}

func newConsoleHandler(w io.Writer, level slog.Level) *consoleHandler {
	return &consoleHandler{w: w, mu: &sync.Mutex{}, level: level}
}

var (
	dim       = lipgloss.NewStyle().Faint(true)
	levelText = map[slog.Level]string{
		LevelTrace: "TRACE", LevelDebug: "DEBUG", LevelInfo: "INFO ", LevelWarn: "WARN ", LevelError: "ERROR",
	}
	levelStyle = map[slog.Level]lipgloss.Style{
		LevelTrace: lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("99")),
		LevelDebug: lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39")),
		LevelInfo:  lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("46")),
		LevelWarn:  lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("214")),
		LevelError: lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("200")),
	}
)

func (h *consoleHandler) Enabled(_ context.Context, l slog.Level) bool { return l >= h.level }

func (h *consoleHandler) Handle(_ context.Context, r slog.Record) error {
	var sb strings.Builder

	lvl, ok := levelText[r.Level]
	if !ok {
		lvl = fmt.Sprintf("%-5s", r.Level.String())
	}

	sb.WriteString(r.Time.Format("15:04:05"))
	sb.WriteString(" ")
	sb.WriteString(dim.Render(fmt.Sprintf("%-20s", caller(r.PC))))
	sb.WriteString(" ")
	sb.WriteString(levelStyle[r.Level].Render(lvl))
	uid := h.uid
	if len(uid) > 8 {
		uid = uid[:8]
	}
	fmt.Fprintf(&sb, " %-8s %-35s %-22s", uid, h.component, r.Message)

	write := func(prefix string, a slog.Attr) {
		v := a.Value.Resolve().String()
		if strings.ContainsAny(v, " \t") {
			v = fmt.Sprintf("%q", v)
		}
		sb.WriteString(" ")
		sb.WriteString(dim.Render(prefix + a.Key + "="))
		sb.WriteString(v)
	}
	for _, a := range h.attrs {
		write("", a)
	}
	r.Attrs(func(a slog.Attr) bool { write(h.prefix, a); return true })
	sb.WriteByte('\n')

	h.mu.Lock()
	defer h.mu.Unlock()
	_, err := io.WriteString(h.w, sb.String())
	return err
}

func (h *consoleHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	c := *h
	c.attrs = append([]slog.Attr{}, h.attrs...)
	for _, a := range attrs {
		if a.Key == "component" {
			c.component = a.Value.String()
			continue
		}
		if a.Key == "uid" {
			c.uid = a.Value.String()
			continue
		}
		a.Key = h.prefix + a.Key
		c.attrs = append(c.attrs, a)
	}
	return &c
}

func (h *consoleHandler) WithGroup(name string) slog.Handler {
	c := *h
	c.prefix = h.prefix + name + "."
	return &c
}

// caller turns the record's PC into "file.go:42".
func caller(pc uintptr) string {
	if pc == 0 {
		return ""
	}
	f, _ := runtime.CallersFrames([]uintptr{pc}).Next()
	return fmt.Sprintf("%s:%d", filepath.Base(f.File), f.Line)
}
