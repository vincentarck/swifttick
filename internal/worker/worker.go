package worker

import (
	"context"
	"log"
	"time"

	"github.com/vince/swifttick/internal/metrics"
	"github.com/vince/swifttick/internal/repository"
)

// ReservationJanitor periodically cleans up zombie tickets.
// DDIA Ch. 11: Background process for eventual consistency.
// SRE Book: "Automate yourself out of a job."
type ReservationJanitor struct {
	sagaRepo repository.SagaRepository
	ttl      time.Duration // How long before RESERVED → zombie
	interval time.Duration // How often to sweep
	cancel   context.CancelFunc
}

// NewReservationJanitor creates a new Janitor.
// ttl: max age for a RESERVED saga before it's considered zombie
// interval: how often the janitor runs a sweep cycle
func NewReservationJanitor(sagaRepo repository.SagaRepository, ttl, interval time.Duration) *ReservationJanitor {
	return &ReservationJanitor{
		sagaRepo: sagaRepo,
		ttl:      ttl,
		interval: interval,
	}
}

// Start begins the janitor loop in a goroutine.
// It will run until ctx is cancelled (graceful shutdown).
func (j *ReservationJanitor) Start(ctx context.Context) {
	ctx, j.cancel = context.WithCancel(ctx)

	go func() {
		log.Printf("🧹 Janitor started (TTL: %v, Interval: %v)", j.ttl, j.interval)
		ticker := time.NewTicker(j.interval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				j.Sweep(ctx)
			case <-ctx.Done():
				log.Println("🧹 Janitor stopped")
				return
			}
		}
	}()
}

// Sweep runs a single cleanup cycle.
// This is the core "business logic" of the Janitor.
func (j *ReservationJanitor) Sweep(ctx context.Context) {
	metrics.JanitorSweepTotal.Inc()
	start := time.Now()
	defer func() {
		metrics.JanitorSweepDuration.Observe(time.Since(start).Seconds())
	}()

	zombies, err := j.sagaRepo.FindExpiredReservations(ctx, j.ttl)
	if err != nil {
		log.Printf("❌ Janitor: failed to find zombies: %v", err)
		metrics.JanitorErrorsTotal.Inc()
		return
	}

	if len(zombies) == 0 {
		return // Nothing to clean
	}

	log.Printf("🧟 Janitor found %d zombie tickets. Releasing...", len(zombies))

	for _, zombie := range zombies {
		if err := j.sagaRepo.CompensateExpired(ctx, zombie.SagaID); err != nil {
			log.Printf("❌ Janitor: failed to compensate saga %s: %v", zombie.SagaID, err)
			metrics.JanitorErrorsTotal.Inc()
			continue // Keep going! Don't let one bad egg stop the cleanup.
		}
		metrics.JanitorTicketsReleased.Inc()
	}

	log.Printf("✨ Janitor sweep complete: released %d tickets", len(zombies))
}

// Stop gracefully stops the janitor.
func (j *ReservationJanitor) Stop() {
	if j.cancel != nil {
		j.cancel()
		log.Println("🧹 Janitor shutdown signal sent")
	}
}
