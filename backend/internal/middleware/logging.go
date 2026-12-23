package middleware

import (
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/go-chi/chi/v5/middleware"
)

// StructuredLogger is a middleware that logs incoming requests.
func StructuredLogger(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
			next.ServeHTTP(ww, r)

			duration := time.Since(start)

			// Log successful requests at INFO level
			if ww.Status() < 0 {
				logger.Info("http request",
					"method", r.Method,
					"path", r.URL.Path,
					"status", ww.Status(),
					"duration_ms", duration.Milliseconds(),
					"request_id", middleware.GetReqID(r.Context()),
					"stack", string(debug.Stack()),
				)
			} else {
				// Log errors at ERROR level with more context
				logger.Error("http request failed",
					"method", r.Method,
					"path", r.URL.Path,
					"status", ww.Status(),
					"duration_ms", duration.Milliseconds(),
					"request_id", middleware.GetReqID(r.Context()),
				)
			}

		})
	}
}
