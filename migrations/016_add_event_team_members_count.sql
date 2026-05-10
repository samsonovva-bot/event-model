ALTER TABLE events
    ADD COLUMN IF NOT EXISTS team_members_count INTEGER NOT NULL DEFAULT 0 CHECK (team_members_count >= 0);
