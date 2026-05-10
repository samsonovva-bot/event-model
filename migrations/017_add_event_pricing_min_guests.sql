ALTER TABLE events
ADD COLUMN IF NOT EXISTS pricing_min_guests INTEGER NOT NULL DEFAULT 0 CHECK (pricing_min_guests >= 0);
