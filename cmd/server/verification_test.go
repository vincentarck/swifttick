package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/vince/swifttick/internal/domain"
)

// TestVerificationScenario runs the full user flow to verify the app logic
// This bypasses shell script networking issues by running client & server together
func TestVerificationScenario(t *testing.T) {
	// 1. Setup Environment
	os.Setenv("DATABASE_URL", "postgres://swifttick:swifttick_secret@localhost:5433/swifttick?sslmode=disable")
	os.Setenv("LOCKING_STRATEGY", "optimistic")
	os.Setenv("SERVER_PORT", "8081") // Use different port to avoid conflicts

	// 2. Start Server in Goroutine
	go main()
	time.Sleep(5 * time.Second) // Wait for startup

	fmt.Println("🚀 Starting Verification Flow...")

	baseURL := "http://localhost:8081"

	// 3. List Events
	resp, err := http.Get(baseURL + "/events")
	if err != nil {
		t.Fatalf("❌ Failed to connect to server: %v", err)
	}
	defer resp.Body.Close()

	var events []domain.Event
	json.NewDecoder(resp.Body).Decode(&events)
	if len(events) == 0 {
		t.Fatal("❌ No events found")
	}
	fmt.Printf("✅ Found Event: %s\n", events[0].Name)

	// 4. Get Ticket
	resp, err = http.Get(baseURL + fmt.Sprintf("/events/%s/tickets?available=true", events[0].ID))
	if err != nil {
		t.Fatal(err)
	}
	var tickets []domain.Ticket
	json.NewDecoder(resp.Body).Decode(&tickets)
	if len(tickets) == 0 {
		t.Fatal("❌ No tickets available")
	}
	ticket := tickets[0]
	fmt.Printf("✅ Found Ticket: %s\n", ticket.SeatNumber)

	// 5. Book Ticket (Idempotency Test)
	bookingReq := domain.BookingRequest{
		UserID:   parseUUID("11111111-1111-1111-1111-111111111111"),
		TicketID: ticket.ID,
	}
	body, _ := json.Marshal(bookingReq)
	idemKey := fmt.Sprintf("verif-%d", time.Now().UnixNano())

	// Request 1
	req, _ := http.NewRequest("POST", baseURL+"/bookings", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", idemKey)

	resp1, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	var b1 domain.BookingResponse
	json.NewDecoder(resp1.Body).Decode(&b1)
	fmt.Printf("✅ Booking 1: %s (Status: %s)\n", b1.Message, b1.Status)

	// Request 2 (Replay)
	req2, _ := http.NewRequest("POST", baseURL+"/bookings", bytes.NewBuffer(body))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set("Idempotency-Key", idemKey)

	resp2, err := http.DefaultClient.Do(req2)
	if err != nil {
		t.Fatal(err)
	}
	var b2 domain.BookingResponse
	json.NewDecoder(resp2.Body).Decode(&b2)
	fmt.Printf("✅ Booking 2: %s (Status: %s)\n", b2.Message, b2.Status)

	if b1.BookingID != b2.BookingID {
		t.Fatalf("❌ Idempotency Failed: IDs do not match (%s vs %s)", b1.BookingID, b2.BookingID)
	}
	fmt.Println("🎉 IDEMPOTENCY VERIFIED!")
}

// Helper to parse UUID without error checking for test simplicity
func parseUUID(s string) uuid.UUID {
	return uuid.MustParse(s)
}
