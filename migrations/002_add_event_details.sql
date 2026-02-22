-- Add event_details JSONB column for denormalized reads (DDIA Ch. 3)
ALTER TABLE tickets ADD COLUMN IF NOT EXISTS event_details JSONB;

-- Create an index on the JSONB column for faster lookups if needed (optional but good practice)
CREATE INDEX IF NOT EXISTS idx_tickets_event_details ON tickets USING GIN (event_details);
