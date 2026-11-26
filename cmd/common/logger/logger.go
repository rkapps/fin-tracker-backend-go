package logger

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const (
	LevelTrace = slog.Level(-8)  // below Debug (-4)
	LevelDebug = slog.LevelDebug // -4
	LevelInfo  = slog.LevelInfo  //  0
	LevelWarn  = slog.LevelWarn  //  4
	LevelError = slog.LevelError //  8
)

// Config holds the log level configuration per component.
// Parsed from LOG_LEVELS env var — e.g. "portfolio=debug,pipeline=info,storage=warn"
type Config struct {
	levels       map[string]slog.Level
	defaultLevel slog.Level
}

// New parses the LOG_LEVELS env var and returns a Config.
func New() *Config {
	c := &Config{
		levels:       make(map[string]slog.Level),
		defaultLevel: slog.LevelInfo,
	}

	env := strings.TrimSpace(os.Getenv("LOG_LEVELS"))
	if env == "" {
		return c
	}

	for _, part := range strings.Split(env, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		kv := strings.SplitN(part, "=", 2)
		if len(kv) == 1 {
			// LOG_LEVELS=trace — global default
			c.defaultLevel = parseLevel(kv[0])
			continue
		}
		// LOG_LEVELS=pipeline=trace
		c.levels[strings.TrimSpace(kv[0])] = parseLevel(kv[1])
	}

	return c
}

// For returns a logger for a component. Level: exact match, then
// parent prefix ("refresher" covers "refresher.coinbase"), then default.
func (c *Config) For(component string) *Logger {
	return c.newLogger(component, c.levelFor(component))
}

// Default returns a logger with the default level and no component.
func (c *Config) Default() *Logger {
	return &Logger{Logger: slog.New(newHandler(c.defaultLevel)), cfg: c}
}

func (c *Config) levelFor(component string) slog.Level {
	if level, ok := c.levels[component]; ok {
		return level
	}
	parts := strings.Split(component, ".")
	for i := len(parts) - 1; i > 0; i-- {
		if level, ok := c.levels[strings.Join(parts[:i], ".")]; ok {
			return level
		}
	}
	return c.defaultLevel
}

func (c *Config) newLogger(component string, level slog.Level) *Logger {
	return &Logger{
		Logger:    slog.New(newHandler(level)).With("component", component),
		cfg:       c,
		component: component,
	}
}

// Logger wraps slog.Logger and adds Trace, Child and uid tracking.
type Logger struct {
	*slog.Logger
	cfg       *Config
	component string
	uid       string
}

// With returns a new Logger with pre-attached fields.
func (l *Logger) With(args ...any) *Logger {
	nl := *l
	nl.Logger = l.Logger.With(args...)
	for i := 0; i+1 < len(args); i += 2 {
		if k, ok := args[i].(string); ok && k == "uid" {
			nl.uid = fmt.Sprint(args[i+1])
		}
	}
	return &nl
}

// Child: "refresher" → "refresher.coinbase". Keeps uid, uses the child's level.
func (l *Logger) Child(name string) *Logger {
	full := name
	if l.component != "" {
		full = l.component + "." + name
	}
	nl := l.cfg.For(full)
	if l.uid != "" {
		nl = nl.With("uid", l.uid)
	}
	return nl
}

// For switches to a different component. Keeps uid, uses that component's level.
func (l *Logger) For(component string) *Logger {
	nl := l.cfg.For(component)
	if l.uid != "" {
		nl = nl.With("uid", l.uid)
	}
	return nl
}

// Trace logs at TRACE level.
func (l *Logger) Trace(msg string, args ...any) { l.trace(context.Background(), msg, args...) }

// TraceCtx logs at TRACE level with context.
func (l *Logger) TraceCtx(ctx context.Context, msg string, args ...any) { l.trace(ctx, msg, args...) }

func (l *Logger) trace(ctx context.Context, msg string, args ...any) {
	if !l.Enabled(ctx, LevelTrace) {
		return
	}
	var pcs [1]uintptr
	runtime.Callers(3, pcs[:]) // skip Callers, trace, Trace/TraceCtx
	r := slog.NewRecord(time.Now(), LevelTrace, msg, pcs[0])
	r.Add(args...)
	_ = l.Handler().Handle(ctx, r)
}

// newHandler: console for local development, JSON for production (Cloud Run).
func newHandler(level slog.Level) slog.Handler {
	if isLocal() {
		return newConsoleHandler(os.Stdout, level)
	}
	return slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level:       level,
		AddSource:   true,
		ReplaceAttr: gcpAttr,
	})
}

// gcpAttr renames slog's built-in keys to the ones Cloud Logging understands.
func gcpAttr(groups []string, a slog.Attr) slog.Attr {
	if len(groups) > 0 {
		return a
	}
	switch a.Key {
	case slog.LevelKey:
		lvl, _ := a.Value.Any().(slog.Level)
		return slog.String("severity", gcpSeverity(lvl))
	case slog.MessageKey:
		a.Key = "message"
	case slog.SourceKey:
		if src, ok := a.Value.Any().(*slog.Source); ok {
			return slog.Any("logging.googleapis.com/sourceLocation", map[string]string{
				"file":     filepath.Base(src.File),
				"line":     strconv.Itoa(src.Line),
				"function": src.Function,
			})
		}
	}
	return a
}

func gcpSeverity(l slog.Level) string {
	switch {
	case l >= LevelError:
		return "ERROR"
	case l >= LevelWarn:
		return "WARNING"
	case l >= LevelInfo:
		return "INFO"
	default:
		return "DEBUG" // DEBUG and TRACE
	}
}

func isLocal() bool {
	env := os.Getenv("ENV")
	return env == "" || env == "local" || env == "development"
}

func parseLevel(level string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "trace":
		return LevelTrace
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
