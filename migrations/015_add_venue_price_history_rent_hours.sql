ALTER TABLE venue_price_history
    ADD COLUMN IF NOT EXISTS rent_hours NUMERIC(10,2) NOT NULL DEFAULT 0 CHECK (rent_hours >= 0);
