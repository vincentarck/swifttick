-- SwiftTick Saga Transactions Schema
-- DDIA Ch. 11: Distributed Transactions & Idempotency

-- Saga Transactions Table
-- Acts as the "State Log" for the Booking Saga.
-- Used to ensure Idempotency and handle retries/failures.
CREATE TABLE IF NOT EXISTS saga_transactions (
    saga_id UUID PRIMARY KEY, -- Idempotency Key (Client Generated, e.g. X-Request-ID)
    ticket_id UUID REFERENCES tickets(id),
    user_id UUID NOT NULL,
    status VARCHAR(20) NOT NULL, -- STARTED, RESERVED, PAID, COMPENSATED, FAILED
    step_result JSONB, -- Stores external API responses (e.g. Bank Payment ID)
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Indexes for quick lookups during recovery or support
CREATE INDEX IF NOT EXISTS idx_saga_transactions_ticket_id ON saga_transactions(ticket_id);
CREATE INDEX IF NOT EXISTS idx_saga_transactions_user_id ON saga_transactions(user_id);
CREATE INDEX IF NOT EXISTS idx_saga_transactions_status ON saga_transactions(status);
