package main

import (
	"context"
	"log"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"github.com/vince/swifttick/internal/config"
	"github.com/vince/swifttick/internal/database"
	"github.com/vince/swifttick/internal/repository"
	"github.com/vince/swifttick/internal/worker"
)

func main() {
	log.Println("🧹 Starting Janitor Verification...")

	// 1. Setup DB
	cfg := config.Load()
	db, err := database.WaitForDatabase(cfg, 5)
	if err != nil {
		log.Fatalf("❌ DB Connection failed: %v", err)
	}
	defer db.Close()

	// 2. Setup Repos & Janitor
	sagaRepo := repository.NewPostgresSagaRepository(db)

	// Fast Janitor for testing: TTL 1 second, Interval 1 second
	// This means any RESERVED ticket older than 1s is a zombie.
	janitor := worker.NewReservationJanitor(sagaRepo, 1*time.Second, 1*time.Second)

	// 3. Seed a Zombie Saga
	sagaID := uuid.New()
	ticketID := uuid.New()
	userID := uuid.New()

	log.Printf("🧟 Seeding Zombie Transaction: %s", sagaID)

	// Create Event & Ticket first (referential integrity)
	eventID := uuid.New()
	_, err = db.Exec(`INSERT INTO events (id, name, venue, event_date, total_tickets) VALUES ($1, 'Janitor Test', 'Void', NOW(), 100)`, eventID)
	if err != nil {
		log.Printf("⚠️  Event insert error (might exist): %v", err)
	}

	_, err = db.Exec(`INSERT INTO tickets (id, event_id, seat_number, price, status, version) VALUES ($1, $2, 'J1', 100, 'available', 1)`, ticketID, eventID)
	if err != nil {
		log.Fatalf("❌ Ticket insert failed: %v", err)
	}

	// Insert Saga as RESERVED, but with updated_at = NOW() - 5 minutes
	// effectively making it a zombie immediately relative to our 1s TTL.
	_, err = db.Exec(`
		INSERT INTO saga_transactions (saga_id, ticket_id, user_id, status, step_result, updated_at)
		VALUES ($1, $2, $3, 'RESERVED', '{}', NOW() - INTERVAL '10 minutes')
	`, sagaID, ticketID, userID)
	if err != nil {
		log.Fatalf("❌ Saga insert failed: %v", err)
	}

	// Manually set ticket updated_at to old time too, though logic depends on Saga updated_at
	// Also ensure ticket is RESERVED in DB (to mimic real state)
	_, err = db.Exec(`UPDATE tickets SET status = 'reserved', user_id = $1 WHERE id = $2`, userID, ticketID)

	// 4. Start Janitor
	ctx, cancel := context.WithCancel(context.Background())
	janitor.Start(ctx)

	// 5. Wait for Sweep
	log.Println("⏳ Waiting for Janitor to sweep...")
	time.Sleep(3 * time.Second) // Wait enough time for 2-3 sweeps

	// 6. Verify Result
	var status string
	err = db.QueryRow(`SELECT status FROM saga_transactions WHERE saga_id = $1`, sagaID).Scan(&status)
	if err != nil {
		log.Fatalf("❌ Failed to query saga status: %v", err)
	}

	var ticketStatus string
	var ticketUser *uuid.UUID
	err = db.QueryRow(`SELECT status, user_id FROM tickets WHERE id = $1`, ticketID).Scan(&ticketStatus, &ticketUser)

	log.Printf("🔍 Post-Sweep check:")
	log.Printf("   Saga Status: %s (Expected: COMPENSATED)", status)
	log.Printf("   Ticket Status: %s (Expected: available/AVAILABLE)", ticketStatus)

	if status == "COMPENSATED" && (ticketStatus == "available" || ticketStatus == "AVAILABLE") && ticketUser == nil {
		log.Println("✅ JANITOR VERIFIED: Zombie Killed.")
	} else {
		log.Fatalf("❌ JANITOR FAILED: Ticket still reserved or Saga not compensated.")
	}

	cancel() // Stop janitor
}
