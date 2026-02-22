package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/vince/swifttick/internal/domain"
	"github.com/vince/swifttick/internal/middleware"
	"github.com/vince/swifttick/internal/service"
)

// BookingHandler handles booking-related HTTP requests
type BookingHandler struct {
	service *service.BookingService
}

// NewBookingHandler creates a new booking handler
func NewBookingHandler(service *service.BookingService) *BookingHandler {
	return &BookingHandler{
		service: service,
	}
}

// CreateBooking handles ticket booking via Service Layer
// POST /bookings
func (h *BookingHandler) CreateBooking(w http.ResponseWriter, r *http.Request) {
	// Get idempotency key from context
	idempotencyKey := middleware.GetIdempotencyKey(r.Context())
	if idempotencyKey == "" {
		http.Error(w, `{"error": "idempotency key not found in context"}`, http.StatusInternalServerError)
		return
	}

	var req domain.BookingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "invalid request body"}`, http.StatusBadRequest)
		return
	}

	// Delegate to Service (The Battlefield)
	resp, err := h.service.CreateBooking(r.Context(), req, idempotencyKey)
	if err != nil {
		// Basic error handling - can be improved
		http.Error(w, err.Error(), http.StatusConflict) // Using Conflict generic for simplicity
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(resp)
}

// GetBooking retrieves booking details using the configured strategy (Join vs Cache)
// GET /bookings/{id}
func (h *BookingHandler) GetBooking(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id") // Go 1.22+ routing
	// Fallback for older Go or mux if needed, but PathValue is standard now.
	// Since we use http.NewServeMux in main.go, assuming Go 1.22

	// If mux doesn't parse {id}, we might need manual parsing if main.go uses old style.
	// Let's assume standard mux.
	if idStr == "" {
		// Try parsing from URL manually if PathValue empty (safety)
		idStr = r.URL.Path[len("/bookings/"):]
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "invalid booking id", http.StatusBadRequest)
		return
	}

	details, err := h.service.GetBookingDetails(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(details)
}

// HealthCheck returns server health status
func HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "healthy",
		"time":   time.Now().Format(time.RFC3339),
	})
}
