CREATE TABLE IF NOT EXISTS event_item_ingredients (
    id BIGSERIAL PRIMARY KEY,
    event_menu_item_id BIGINT NOT NULL REFERENCES event_menu_items(id) ON DELETE CASCADE,
    ingredient_id BIGINT NOT NULL REFERENCES ingredients(id) ON DELETE RESTRICT,
    planned_quantity NUMERIC(12,3) NOT NULL DEFAULT 0 CHECK (planned_quantity >= 0),
    planned_unit_price NUMERIC(12,2) NOT NULL DEFAULT 0 CHECK (planned_unit_price >= 0),
    planned_total NUMERIC(14,2) NOT NULL DEFAULT 0 CHECK (planned_total >= 0),
    actual_quantity NUMERIC(12,3) NOT NULL DEFAULT 0 CHECK (actual_quantity >= 0),
    actual_unit_price NUMERIC(12,2) NOT NULL DEFAULT 0 CHECK (actual_unit_price >= 0),
    actual_total NUMERIC(14,2) NOT NULL DEFAULT 0 CHECK (actual_total >= 0),
    notes TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    UNIQUE (event_menu_item_id, ingredient_id)
);

ALTER TABLE event_item_ingredients
ADD COLUMN IF NOT EXISTS actual_quantity NUMERIC(12,3) NOT NULL DEFAULT 0 CHECK (actual_quantity >= 0);

ALTER TABLE event_item_ingredients
ADD COLUMN IF NOT EXISTS actual_unit_price NUMERIC(12,2) NOT NULL DEFAULT 0 CHECK (actual_unit_price >= 0);

ALTER TABLE event_item_ingredients
ADD COLUMN IF NOT EXISTS actual_total NUMERIC(14,2) NOT NULL DEFAULT 0 CHECK (actual_total >= 0);

ALTER TABLE event_item_ingredients
ADD COLUMN IF NOT EXISTS notes TEXT;

CREATE INDEX IF NOT EXISTS idx_event_item_ingredients_event_menu_item_id
ON event_item_ingredients(event_menu_item_id);
