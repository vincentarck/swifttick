package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// Metrics for SwiftTick observability
// DDIA Ch. 1: Reliability requires monitoring
var (
	// Request metrics
	RequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "swifttick_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "endpoint", "status"},
	)

	RequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "swifttick_request_duration_seconds",
			Help:    "HTTP request duration in seconds",
			Buckets: []float64{.001, .005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10},
		},
		[]string{"method", "endpoint", "mode"},
	)

	// Battle of Architectures specific metrics
	DatabaseLockRetriesTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "swifttick_database_lock_retries_total",
			Help: "Total number of database lock retries (optimistic or pessimistic)",
		},
		[]string{"mode"},
	)

	// Booking specific metrics
	BookingsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "swifttick_bookings_total",
			Help: "Total number of booking attempts",
		},
		[]string{"status", "locking_strategy"},
	)

	BookingDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "swifttick_booking_duration_seconds",
			Help:    "Booking operation duration in seconds",
			Buckets: []float64{.001, .005, .01, .025, .05, .1, .25, .5, 1},
		},
		[]string{"locking_strategy"},
	)

	// Concurrency control metrics
	OptimisticLockConflicts = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "swifttick_optimistic_lock_conflicts_total",
			Help: "Total number of optimistic lock conflicts (version mismatches)",
		},
	)

	OptimisticLockRetries = promauto.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "swifttick_optimistic_lock_retries",
			Help:    "Number of retries needed for optimistic locking",
			Buckets: []float64{0, 1, 2, 3, 4, 5},
		},
	)

	// Idempotency metrics
	IdempotencyHits = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "swifttick_idempotency_hits_total",
			Help: "Total number of idempotency cache hits (duplicate requests)",
		},
	)

	// Database connection pool metrics (for saturation monitoring)
	DBPoolOpenConnections = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "swifttick_db_pool_open_connections",
			Help: "Number of open database connections",
		},
	)

	DBPoolInUseConnections = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "swifttick_db_pool_in_use_connections",
			Help: "Number of in-use database connections",
		},
	)

	// Repository Observability (DDIA Ch. 1 & 3)
	RepoTxnDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "swifttick_repo_txn_duration_seconds",
			Help:    "Repository transaction duration in seconds",
			Buckets: []float64{.001, .005, .01, .025, .05, .1, .25, .5, 1},
		},
		[]string{"method", "status"},
	)

	RepoRetryCount = promauto.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "swifttick_repo_retry_count",
			Help:    "Number of retries performed by the repository",
			Buckets: []float64{0, 1, 2, 3, 4, 5},
		},
	)

	SystemOverloadErrors = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "swifttick_system_overload_errors_total",
			Help: "Total number of requests rejected due to system overload (Circuit Breaker)",
		},
	)

	// Janitor (Background Worker) metrics - Phase 3
	JanitorSweepTotal = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "swifttick_janitor_sweep_total",
			Help: "Total number of janitor sweep cycles executed",
		},
	)

	JanitorTicketsReleased = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "swifttick_janitor_tickets_released_total",
			Help: "Total number of zombie tickets released by the janitor",
		},
	)

	JanitorErrorsTotal = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "swifttick_janitor_errors_total",
			Help: "Total number of errors during janitor operations",
		},
	)

	JanitorSweepDuration = promauto.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "swifttick_janitor_sweep_duration_seconds",
			Help:    "Duration of a single janitor sweep cycle",
			Buckets: []float64{.01, .05, .1, .25, .5, 1, 2.5, 5},
		},
	)
)
