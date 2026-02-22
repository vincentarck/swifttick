package payment

import (
	"context"
	"errors"
	"log"
	"math/rand"
	"time"

	"github.com/google/uuid"
)

// Service defines payment operations
type Service struct {
	// Add config for failure rate if needed
}

func NewService() *Service {
	return &Service{}
}

// Process simulating a call to Stripe/Midtrans
// DDIA Ch. 8: Unreliable Networks & Delays
func (s *Service) Process(ctx context.Context, userID uuid.UUID) error {
	// Simulate Network Latency (100ms - 500ms)
	latency := time.Duration(100+rand.Intn(400)) * time.Millisecond
	select {
	case <-time.After(latency):
		// Simulate Random Failure (20% chance)
		if rand.Float32() < 0.2 {
			log.Printf("❌ Payment Gateway Rejected: User %s", userID)
			return errors.New("insufficient funds")
		}
		log.Printf("✅ Payment Gateway Success: User %s (Latency: %v)", userID, latency)
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
