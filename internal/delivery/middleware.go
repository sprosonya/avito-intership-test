package delivery

import (
	"log/slog"
	"net/http"
	"time"
)

func LoggingMiddleware(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			requestLog := log.With(
				"method", r.Method,
				"path", r.URL.Path,
				"remote_addr", r.RemoteAddr,
			)

			requestLog.Info("request started")

			next.ServeHTTP(w, r)

			requestLog.Info("request completed",
				"duration", time.Since(start).String(),
			)
		})
	}
}
