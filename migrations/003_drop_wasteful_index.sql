-- FinOps Optimization (DDIA Ch. 3): Drop wasteful index
-- Reason: We only query tickets by ID (Primary Key). We do NOT filter by event_details content.
-- This index causes Write Amplification (IOPS cost) without any Read benefit.

DROP INDEX IF EXISTS idx_tickets_event_details;
