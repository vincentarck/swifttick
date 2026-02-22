package middleware

import (
	"log"
	"net/http"
	"time"

	"github.com/vince/swifttick/internal/metrics"
)

// Logger logs incoming requests with timing information
func Logger(mode string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			// Wrap response writer to capture status code
			wrapped := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

			next.ServeHTTP(wrapped, r)

			duration := time.Since(start)

			idempotencyKey := r.Header.Get("Idempotency-Key")
			if idempotencyKey == "" {
				idempotencyKey = "-"
			}

			log.Printf(
				"[%s] %s %s %d %s %v",
				r.Method,
				r.URL.Path,
				r.RemoteAddr,
				wrapped.statusCode,
				idempotencyKey,
				duration,
			)

			// Record metrics
			metrics.RequestsTotal.WithLabelValues(r.Method, r.URL.Path, http.StatusText(wrapped.statusCode)).Inc()
			metrics.RequestDuration.WithLabelValues(r.Method, r.URL.Path, mode).Observe(duration.Seconds())
		})
	}
}

// responseWriter wraps http.ResponseWriter to capture status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}
