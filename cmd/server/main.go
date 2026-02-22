package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/vince/swifttick/internal/config"
	"github.com/vince/swifttick/internal/database"
	"github.com/vince/swifttick/internal/handler"
	"github.com/vince/swifttick/internal/metrics"
	"github.com/vince/swifttick/internal/middleware"
	"github.com/vince/swifttick/internal/payment"
	"github.com/vince/swifttick/internal/repository"
	"github.com/vince/swifttick/internal/saga"
	"github.com/vince/swifttick/internal/service"
	"github.com/vince/swifttick/internal/worker"
)

func main() {
	log.Println("🎫 SwiftTick - High-Concurrency Ticketing System")
	log.Println("📚 DDIA Concepts: Reliability, Data Models, Transactions")

	// Load configuration
	cfg := config.Load()
	log.Printf("🔧 Locking Strategy: %s", cfg.LockingStrategy)
	log.Printf("🌍 App Mode: %s", cfg.AppEnvMode)
	log.Printf("🔌 Database: %s", maskConnectionString(cfg.DatabaseURL))

	// Connect to database with retry
	db, err := database.WaitForDatabase(cfg, 5)
	if err != nil {
		log.Fatalf("❌ Failed to connect to database: %v", err)
	}
	defer db.Close()
	log.Println("✅ Database connected")

	// Start DB pool metrics collector
	go collectDBPoolMetrics(db)

	// Initialize repositories
	eventRepo := repository.NewEventRepository(db)
	ticketRepo := repository.NewTicketRepository(db, cfg)
	bookingRepo := repository.NewBookingRepository(db)
	sagaRepo := repository.NewPostgresSagaRepository(db)

	// Initialize Distributed Components
	paymentService := payment.NewService()
	bookingSaga := saga.NewBookingSaga(db, ticketRepo, paymentService, sagaRepo)

	// Initialize services
	bookingService := service.NewBookingService(ticketRepo, bookingRepo, bookingSaga, cfg.LockingStrategy)

	// Initialize Background Worker (The Janitor)
	// DDIA Ch. 11: Asynchronous repair process
	// TTL: 5 minutes (Tickets stuck in RESERVED > 5m are zombies)
	// Interval: 30 seconds (Sweep every 30s)
	janitor := worker.NewReservationJanitor(sagaRepo, 5*time.Minute, 30*time.Second)

	// Start Janitor
	ctxWorker, cancelWorker := context.WithCancel(context.Background())
	defer cancelWorker() // Stop janitor on exit
	janitor.Start(ctxWorker)

	// Initialize handlers
	eventHandler := handler.NewEventHandler(eventRepo, ticketRepo)
	bookingHandler := handler.NewBookingHandler(bookingService)

	// Setup routes
	mux := http.NewServeMux()

	// Health check
	mux.HandleFunc("GET /health", handler.HealthCheck)

	// Events API
	mux.HandleFunc("GET /events", eventHandler.ListEvents)
	mux.HandleFunc("GET /events/{id}", eventHandler.GetEvent)
	mux.HandleFunc("GET /events/{id}/tickets", eventHandler.ListTickets)

	// Bookings API
	// POST /bookings
	createBookingHandler := middleware.Idempotency(bookingRepo)(http.HandlerFunc(bookingHandler.CreateBooking))
	mux.Handle("POST /bookings", createBookingHandler)
	// GET /bookings/{id}
	mux.HandleFunc("GET /bookings/{id}", bookingHandler.GetBooking)

	// Prometheus metrics endpoint
	mux.Handle("GET /metrics", promhttp.Handler())

	// Apply global middleware
	var finalHandler http.Handler = mux
	finalHandler = middleware.Logger(cfg.AppEnvMode)(finalHandler)
	finalHandler = middleware.Recovery(finalHandler)

	// Create server
	server := &http.Server{
		Addr:         ":" + cfg.ServerPort,
		Handler:      finalHandler,
		ReadTimeout:  cfg.ServerReadTimeout,
		WriteTimeout: cfg.ServerWriteTimeout,
	}

	// Start server in goroutine
	go func() {
		log.Printf("🚀 Server starting on http://localhost:%s", cfg.ServerPort)
		log.Printf("📊 Metrics available at http://localhost:%s/metrics", cfg.ServerPort)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("❌ Server error: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("⏳ Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("❌ Server forced to shutdown: %v", err)
	}

	log.Println("👋 Server exited gracefully")
}

// collectDBPoolMetrics periodically updates DB connection pool metrics
func collectDBPoolMetrics(db *sql.DB) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		stats := db.Stats()
		metrics.DBPoolOpenConnections.Set(float64(stats.OpenConnections))
		metrics.DBPoolInUseConnections.Set(float64(stats.InUse))
	}
}

// maskConnectionString hides password in connection string for logging
func maskConnectionString(connStr string) string {
	// Simple masking - in production, use proper parsing
	return "postgres://***:***@localhost:5432/swifttick"
}
