ALTER TABLE event_venues
ADD COLUMN IF NOT EXISTS rent_hours NUMERIC(10,2) NOT NULL DEFAULT 0;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conrelid = 'event_venues'::regclass
          AND conname = 'event_venues_rent_hours_nonnegative'
    ) THEN
        ALTER TABLE event_venues
        ADD CONSTRAINT event_venues_rent_hours_nonnegative
        CHECK (rent_hours >= 0);
    END IF;
END $$;
