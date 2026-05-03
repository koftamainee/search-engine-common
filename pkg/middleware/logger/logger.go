package logger

import (
	"net/http"
	"time"

	"github.com/koftamainee/search-engine-common/pkg/middleware"
	"github.com/koftamainee/search-engine-common/pkg/middleware/logctx"
	"github.com/koftamainee/search-engine-common/pkg/middleware/requestid"
)

func Middleware() middleware.Middleware {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			wrapped := &responseWriter{ResponseWriter: w, status: http.StatusOK}
			next(wrapped, r)

			log := logctx.GetLogger(r)
			requestID := requestid.GetID(r)

			elapsed := time.Since(start)

			log.Info("HTTP request",
				"method", r.Method,
				"host", r.Host,
				"route", r.URL.Path,
				"query_parameters", r.URL.RawQuery,
				"user_agent", r.UserAgent(),
				"status_code", wrapped.status,
				"peer", r.RemoteAddr,
				"busy", elapsed.Microseconds(),
				"request_id", requestID,
			)
		}
	}
}

type responseWriter struct {
	http.ResponseWriter
	status      int
	wroteHeader bool
}

func (rw *responseWriter) WriteHeader(status int) {
	if !rw.wroteHeader {
		rw.status = status
		rw.wroteHeader = true
		rw.ResponseWriter.WriteHeader(status)
	}
}
