package logctx

import (
	"context"
	"log/slog"
	"net/http"
	"os"

	"github.com/koftamainee/search-engine-common/pkg/middleware"
)

type contextKey string

const LoggerKey contextKey = "logger"

var defaultLogger *slog.Logger

func init() {
	defaultLogger = slog.New(slog.NewTextHandler(os.Stdout, nil))
}

func Middleware(log *slog.Logger) middleware.Middleware {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			ctx := context.WithValue(r.Context(), LoggerKey, log)
			next(w, r.WithContext(ctx))
		}
	}
}

func GetLogger(r *http.Request) *slog.Logger {
	log, ok := r.Context().Value(LoggerKey).(*slog.Logger)
	if !ok {
		return defaultLogger
	}
	return log
}
