-- SwiftTick Initial Schema
-- DDIA Ch. 2 & 7: Data Models & Transactions

-- Events table (concerts, matches, etc.)
CREATE TABLE IF NOT EXISTS events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    venue VARCHAR(255) NOT NULL,
    event_date TIMESTAMP NOT NULL,
    total_tickets INTEGER NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Tickets with version for Optimistic Locking (DDIA Ch. 7)
CREATE TABLE IF NOT EXISTS tickets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id UUID REFERENCES events(id) ON DELETE CASCADE,
    seat_number VARCHAR(20) NOT NULL,
    price DECIMAL(10,2) NOT NULL,
    status VARCHAR(20) DEFAULT 'available', -- available, reserved, sold
    user_id UUID, -- Who booked this ticket
    version INTEGER DEFAULT 1, -- Critical: Optimistic Locking version
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(event_id, seat_number)
);

-- Indexes for high-concurrency ticket lookups
CREATE INDEX IF NOT EXISTS idx_tickets_event_status ON tickets(event_id, status);
CREATE INDEX IF NOT EXISTS idx_tickets_version ON tickets(id, version);

-- Bookings with Idempotency Key storage (DDIA Ch. 11: Exactly-Once Semantics)
CREATE TABLE IF NOT EXISTS bookings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    idempotency_key VARCHAR(64) UNIQUE NOT NULL,
    user_id UUID NOT NULL,
    ticket_id UUID REFERENCES tickets(id),
    total_amount DECIMAL(10,2) NOT NULL,
    status VARCHAR(20) DEFAULT 'pending', -- pending, confirmed, failed
    response_body JSONB, -- Cached response for idempotent replay
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_bookings_idempotency ON bookings(idempotency_key);

-- Seed data for testing
INSERT INTO events (id, name, venue, event_date, total_tickets) VALUES 
    ('550e8400-e29b-41d4-a716-446655440001', 'Taylor Swift - Eras Tour', 'Gelora Bung Karno', '2026-03-15 19:00:00', 50000),
    ('550e8400-e29b-41d4-a716-446655440002', 'Coldplay - Music of the Spheres', 'JIS Stadium', '2026-04-20 20:00:00', 40000);

-- Generate sample tickets for first event (100 tickets for testing)
INSERT INTO tickets (event_id, seat_number, price)
SELECT 
    '550e8400-e29b-41d4-a716-446655440001',
    'A' || LPAD(generate_series::text, 3, '0'),
    CASE 
        WHEN generate_series <= 20 THEN 5000000.00  -- VIP
        WHEN generate_series <= 50 THEN 2500000.00  -- Gold
        ELSE 1000000.00  -- Regular
    END
FROM generate_series(1, 100);
