package handler

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"

	"github.com/vince/swifttick/internal/repository"
)

// EventHandler handles event-related HTTP requests
type EventHandler struct {
	eventRepo  *repository.EventRepository
	ticketRepo *repository.TicketRepository
}

// NewEventHandler creates a new event handler
func NewEventHandler(eventRepo *repository.EventRepository, ticketRepo *repository.TicketRepository) *EventHandler {
	return &EventHandler{
		eventRepo:  eventRepo,
		ticketRepo: ticketRepo,
	}
}

// ListEvents returns all events
// GET /events
func (h *EventHandler) ListEvents(w http.ResponseWriter, r *http.Request) {
	events, err := h.eventRepo.List(r.Context())
	if err != nil {
		http.Error(w, `{"error": "failed to list events"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(events)
}

// GetEvent returns a single event by ID
// GET /events/{id}
func (h *EventHandler) GetEvent(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, `{"error": "invalid event ID"}`, http.StatusBadRequest)
		return
	}

	event, err := h.eventRepo.GetByID(r.Context(), id)
	if err != nil {
		http.Error(w, `{"error": "event not found"}`, http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(event)
}

// ListTickets returns all tickets for an event
// GET /events/{id}/tickets
func (h *EventHandler) ListTickets(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, `{"error": "invalid event ID"}`, http.StatusBadRequest)
		return
	}

	// Check query param for available only
	availableOnly := r.URL.Query().Get("available") == "true"

	var tickets interface{}
	if availableOnly {
		tickets, err = h.ticketRepo.ListAvailableByEvent(r.Context(), id)
	} else {
		tickets, err = h.ticketRepo.ListByEvent(r.Context(), id)
	}

	if err != nil {
		http.Error(w, `{"error": "failed to list tickets"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tickets)
}
