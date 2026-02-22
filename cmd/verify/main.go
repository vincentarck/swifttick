package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
)

// Config
const BaseURL = "http://localhost:8080"
const TestEventID = "99999999-9999-9999-9999-999999999999"

func main() {
	log.Println("🚀 Starting SwiftTick Verification (Chaos Auditor Mode)...")
	log.Printf("📅 Using Reliable Test Event: %s", TestEventID)

	// 1. Find an Available Ticket
	ticketID, err := findAvailableTicket(TestEventID)
	if err != nil {
		log.Fatalf("❌ Failed to find ticket: %v. (Did you run the seed SQL?)", err)
	}
	log.Printf("🎯 Targeted Ticket: %s", ticketID)

	// 2. Generate Booking Data
	userID := "11111111-1111-1111-1111-111111111111"
	idempotencyKey := uuid.New().String()
	log.Printf("🔑 Idempotency Key: %s", idempotencyKey)

	payload := map[string]interface{}{
		"user_id":   userID,
		"ticket_id": ticketID,
	}
	body, _ := json.Marshal(payload)

	// 3. First Request (Booking)
	url := fmt.Sprintf("%s/bookings", BaseURL)
	log.Println("⚡ Sending Booking Request 1...")
	status1, _ := sendRequest("POST", url, idempotencyKey, body)
	log.Printf("   Response 1: Status=%d", status1)

	if status1 != http.StatusCreated && status1 != http.StatusOK {
		log.Fatalf("❌ Booking 1 Failed! Expected 200/201, got %d", status1)
	}

	// 4. Second Request (Replay - Idempotency Check)
	log.Println("🔁 Sending Booking Request 2 (Replay)...")
	status2, _ := sendRequest("POST", url, idempotencyKey, body)
	log.Printf("   Response 2: Status=%d", status2)

	// 5. Validation
	// Depending on implementation, replay might return 200 OK (with old body) or 201 Created (since idempotency handles duplicate)
	// Key is: It SUCCEEDS without error.
	if status2 == http.StatusOK || status2 == http.StatusCreated {
		log.Println("✅ IDEMPOTENCY VERIFIED: Server returned Success for duplicate key.")
		log.Println("🎓 Verification Complete. You are ready for Phase 3.")
	} else {
		log.Fatalf("❌ IDEMPOTENCY FAILED: Replay returned error status %d", status2)
	}
}

func findAvailableTicket(eventID string) (string, error) {
	resp, err := http.Get(fmt.Sprintf("%s/events/%s/tickets", BaseURL, eventID))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("server returned %d", resp.StatusCode)
	}

	var tickets []map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&tickets); err != nil {
		return "", err
	}

	for _, t := range tickets {
		if status, ok := t["status"].(string); ok && status == "available" {
			return t["id"].(string), nil
		}
	}

	return "", fmt.Errorf("no available tickets found for event %s", eventID)
}

func sendRequest(method, url, key string, body []byte) (int, string) {
	req, _ := http.NewRequest(method, url, bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return 0, err.Error()
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(respBody)
}
