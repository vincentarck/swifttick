-- Add a new event and tickets specifically for testing
INSERT INTO events (id, name, total_tickets, date) 
VALUES ('99999999-9999-9999-9999-999999999999', 'Chaos Test Event', 10, NOW())
ON CONFLICT (id) DO NOTHING;

INSERT INTO tickets (id, event_id, seat_number, price, status, version, created_at, updated_at)
VALUES 
(gen_random_uuid(), '99999999-9999-9999-9999-999999999999', 'A1', 100000, 'available', 1, NOW(), NOW()),
(gen_random_uuid(), '99999999-9999-9999-9999-999999999999', 'A2', 100000, 'available', 1, NOW(), NOW()),
(gen_random_uuid(), '99999999-9999-9999-9999-999999999999', 'A3', 100000, 'available', 1, NOW(), NOW())
ON CONFLICT DO NOTHING;
