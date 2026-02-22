-- Migration: Partial Index for Zombie Ticket Detection
-- DDIA Ch. 3: Efficient Indexing Strategy
-- A partial index ONLY indexes rows where status = 'RESERVED'
-- This means the index is tiny (only zombie candidates), not the entire table.

CREATE INDEX IF NOT EXISTS idx_saga_reserved_updated
    ON saga_transactions (updated_at)
    WHERE status = 'RESERVED';
