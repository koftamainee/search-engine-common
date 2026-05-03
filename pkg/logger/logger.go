package logger

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"runtime"
	"time"
)

type contextKey string

const (
	loggerKey    contextKey = "logger"
	requestIDKey contextKey = "request_id"
)

type Config struct {
	Level     slog.Level
	JSON      bool
	AddSource bool
	Color     bool
}

var defaultLogger *slog.Logger

func init() {
	defaultLogger = New(Config{
		Level:     slog.LevelInfo,
		JSON:      false,
		AddSource: false,
		Color:     false,
	})
}

func New(cfg Config) *slog.Logger {
	var handler slog.Handler

	opts := &slog.HandlerOptions{
		Level:       cfg.Level,
		AddSource:   cfg.AddSource,
		ReplaceAttr: replaceAttr,
	}

	if cfg.JSON {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	} else if cfg.Color {
		handler = NewColorHandler(os.Stdout, opts)
	} else {
		handler = slog.NewTextHandler(os.Stdout, opts)
	}

	return slog.New(handler)
}

type ColorHandler struct {
	opts *slog.HandlerOptions
	w    io.Writer
}

func NewColorHandler(w io.Writer, opts *slog.HandlerOptions) *ColorHandler {
	if opts == nil {
		opts = &slog.HandlerOptions{}
	}
	return &ColorHandler{opts: opts, w: w}
}

func (h *ColorHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return level >= h.opts.Level.Level()
}

func (h *ColorHandler) Handle(ctx context.Context, r slog.Record) error {
	var levelColor string
	switch r.Level {
	case slog.LevelDebug:
		levelColor = "\033[36mDEBUG\033[0m"
	case slog.LevelInfo:
		levelColor = "\033[32mINFO\033[0m"
	case slog.LevelWarn:
		levelColor = "\033[33mWARN\033[0m"
	case slog.LevelError:
		levelColor = "\033[31mERROR\033[0m"
	default:
		levelColor = r.Level.String()
	}

	timeStr := r.Time.Format(time.RFC3339)
	msg := r.Message

	var source string
	if h.opts.AddSource && r.PC != 0 {
		fs := runtime.CallersFrames([]uintptr{r.PC})
		f, _ := fs.Next()
		source = fmt.Sprintf(" source=%s:%d", f.File, f.Line)
	}

	var attrs string
	r.Attrs(func(a slog.Attr) bool {
		if a.Key != slog.LevelKey && a.Key != slog.TimeKey && a.Key != slog.MessageKey {
			attrs += fmt.Sprintf(" %s=%v", a.Key, a.Value.Any())
		}
		return true
	})

	_, err := fmt.Fprintf(h.w, "%s %s%s %s%s\n", timeStr, levelColor, source, msg, attrs)
	return err
}

func (h *ColorHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	newOpts := *h.opts
	return &ColorHandler{
		opts: &newOpts,
		w:    h.w,
	}
}

func (h *ColorHandler) WithGroup(name string) slog.Handler {
	newOpts := *h.opts
	return &ColorHandler{
		opts: &newOpts,
		w:    h.w,
	}
}

func replaceAttr(_ []string, a slog.Attr) slog.Attr {
	switch a.Key {
	case slog.TimeKey:
		if t, ok := a.Value.Any().(time.Time); ok {
			a.Value = slog.StringValue(t.Format(time.RFC3339))
		}
	case slog.LevelKey:
		if l, ok := a.Value.Any().(slog.Level); ok {
			a.Value = slog.StringValue(l.String())
		}
	}
	return a
}

func ToContext(ctx context.Context, logger *slog.Logger) context.Context {
	return context.WithValue(ctx, loggerKey, logger)
}

func FromContext(ctx context.Context) *slog.Logger {
	if ctx == nil {
		return defaultLogger
	}
	if logger, ok := ctx.Value(loggerKey).(*slog.Logger); ok && logger != nil {
		return logger
	}
	return defaultLogger
}

func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, requestIDKey, requestID)
}

func RequestID(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if id, ok := ctx.Value(requestIDKey).(string); ok {
		return id
	}
	return ""
}

func FromContextWithFields(ctx context.Context) *slog.Logger {
	log := FromContext(ctx)
	if requestID := RequestID(ctx); requestID != "" {
		log = log.With("request_id", requestID)
	}
	return log
}

func NewContextWithLogger(ctx context.Context, cfg Config) context.Context {
	logger := New(cfg)
	return ToContext(ctx, logger)
}

func NewContextWithRequestID(ctx context.Context, requestID string, cfg Config) context.Context {
	ctx = WithRequestID(ctx, requestID)
	ctx = NewContextWithLogger(ctx, cfg)
	return ctx
}

func Log() *slog.Logger {
	return defaultLogger
}

func SetDefault(logger *slog.Logger) {
	defaultLogger = logger
	slog.SetDefault(logger)
}

func Debug(ctx context.Context, msg string, args ...any) {
	FromContextWithFields(ctx).Debug(msg, args...)
}

func Info(ctx context.Context, msg string, args ...any) {
	FromContextWithFields(ctx).Info(msg, args...)
}

func Warn(ctx context.Context, msg string, args ...any) {
	FromContextWithFields(ctx).Warn(msg, args...)
}

func Error(ctx context.Context, msg string, args ...any) {
	FromContextWithFields(ctx).Error(msg, args...)
}
