package logger

import (
	"context"
	"log/slog"
	"os"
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
}

var defaultLogger *slog.Logger

func init() {
	defaultLogger = New(Config{
		Level:     slog.LevelInfo,
		JSON:      false,
		AddSource: false,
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
	} else {
		handler = slog.NewTextHandler(os.Stdout, opts)
	}

	return slog.New(handler)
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
	log := FromContextWithFields(ctx)
	log.Debug(msg, args...)
}

func Info(ctx context.Context, msg string, args ...any) {
	log := FromContextWithFields(ctx)
	log.Info(msg, args...)
}

func Warn(ctx context.Context, msg string, args ...any) {
	log := FromContextWithFields(ctx)
	log.Warn(msg, args...)
}

func Error(ctx context.Context, msg string, args ...any) {
	log := FromContextWithFields(ctx)
	log.Error(msg, args...)
}
