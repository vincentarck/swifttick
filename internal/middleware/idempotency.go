package middleware

import (
	"context"
	"net/http"

	"github.com/vince/swifttick/internal/metrics"
	"github.com/vince/swifttick/internal/repository"
)

// ContextKey for storing idempotency key in request context
type ContextKey string

const IdempotencyKeyContextKey ContextKey = "idempotency_key"

// Idempotency middleware checks for duplicate requests using Idempotency-Key header
// DDIA Ch. 11: Exactly-Once Semantics implementation
// This prevents double-charging when network failures cause client retries
func Idempotency(bookingRepo *repository.BookingRepository) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Only apply to POST requests (state-changing operations)
			if r.Method != http.MethodPost {
				next.ServeHTTP(w, r)
				return
			}

			key := r.Header.Get("Idempotency-Key")
			if key == "" {
				http.Error(w, `{"error": "Idempotency-Key header is required for POST requests"}`, http.StatusBadRequest)
				return
			}

			// Check if we've seen this key before
			existingBooking, err := bookingRepo.GetByIdempotencyKey(r.Context(), key)
			if err == nil && existingBooking != nil {
				// Cache hit! Return the cached response without reprocessing
				metrics.IdempotencyHits.Inc()

				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("X-Idempotency-Replay", "true") // Indicate this is a replayed response
				w.WriteHeader(http.StatusOK)
				w.Write(existingBooking.ResponseBody)
				return
			}

			// Store key in context for downstream handlers
			ctx := context.WithValue(r.Context(), IdempotencyKeyContextKey, key)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// GetIdempotencyKey extracts the idempotency key from request context
func GetIdempotencyKey(ctx context.Context) string {
	if key, ok := ctx.Value(IdempotencyKeyContextKey).(string); ok {
		return key
	}
	return ""
}
