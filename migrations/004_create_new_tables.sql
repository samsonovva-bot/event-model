-- =========================================================
-- 1. Пользователи
-- =========================================================
CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    age INTEGER NOT NULL CHECK (age > 0),
    email TEXT NOT NULL UNIQUE,
    phone TEXT NOT NULL,
    quantity_event INTEGER NOT NULL DEFAULT 0 CHECK (quantity_event >= 0),
    experience INTEGER NOT NULL DEFAULT 0 CHECK (experience >= 0),
    role TEXT NOT NULL DEFAULT 'user'
        CHECK (role IN ('admin', 'moderator', 'user')),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- =========================================================
-- 2. Ингредиенты
--    Общий справочник ингредиентов
-- =========================================================
CREATE TABLE ingredients (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    unit TEXT NOT NULL DEFAULT 'pcs',
    current_price NUMERIC(12,2) NOT NULL DEFAULT 0 CHECK (current_price >= 0),
    product_url TEXT,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_by BIGINT NOT NULL REFERENCES users(id),
    status TEXT NOT NULL DEFAULT 'pending_review'
        CHECK (status IN ('draft', 'pending_review', 'published', 'rejected', 'archived')),
    approved_by BIGINT REFERENCES users(id),
    approved_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX ux_ingredients_name
    ON ingredients (LOWER(name));

-- =========================================================
-- 3. Позиции меню
--    Может быть либо recipe, либо purchased
-- =========================================================
CREATE TABLE menu_items (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    item_type TEXT NOT NULL
        CHECK (item_type IN ('recipe', 'purchased')),
    unit TEXT NOT NULL DEFAULT 'pcs',
    current_price NUMERIC(12,2) NOT NULL DEFAULT 0 CHECK (current_price >= 0),
    product_url TEXT,
    description TEXT,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_by BIGINT NOT NULL REFERENCES users(id),
    status TEXT NOT NULL DEFAULT 'pending_review'
        CHECK (status IN ('draft', 'pending_review', 'published', 'rejected', 'archived')),
    approved_by BIGINT REFERENCES users(id),
    approved_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX ux_menu_items_name
    ON menu_items (LOWER(name));

-- =========================================================
-- 4. Состав recipe-позиций
--    Связь menu_items <-> ingredients
-- =========================================================
CREATE TABLE menu_item_ingredients (
    id BIGSERIAL PRIMARY KEY,
    menu_item_id BIGINT NOT NULL REFERENCES menu_items(id) ON DELETE CASCADE,
    ingredient_id BIGINT NOT NULL REFERENCES ingredients(id),
    quantity NUMERIC(12,3) NOT NULL CHECK (quantity > 0),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    UNIQUE (menu_item_id, ingredient_id)
);

-- =========================================================
-- 5. Мероприятия
-- =========================================================
CREATE TABLE events (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    event_date TIMESTAMP NOT NULL,
    author_id BIGINT NOT NULL REFERENCES users(id),
    release TEXT,
    population INTEGER NOT NULL DEFAULT 0 CHECK (population >= 0),
    team_members_count INTEGER NOT NULL DEFAULT 0 CHECK (team_members_count >= 0),
    pricing_min_guests INTEGER NOT NULL DEFAULT 0 CHECK (pricing_min_guests >= 0),
    public_url TEXT,
    is_public BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- =========================================================
-- 6. Позиции меню внутри мероприятия
--    Здесь фиксируются quantities и snapshot-цены на момент события
-- =========================================================
CREATE TABLE event_menu_items (
    id BIGSERIAL PRIMARY KEY,
    event_id BIGINT NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    menu_item_id BIGINT NOT NULL REFERENCES menu_items(id),
    planned_quantity NUMERIC(12,3) NOT NULL DEFAULT 0 CHECK (planned_quantity >= 0),
    actual_quantity NUMERIC(12,3) NOT NULL DEFAULT 0 CHECK (actual_quantity >= 0),
    planned_unit_price NUMERIC(12,2) NOT NULL DEFAULT 0 CHECK (planned_unit_price >= 0),
    actual_unit_price NUMERIC(12,2) NOT NULL DEFAULT 0 CHECK (actual_unit_price >= 0),
    planned_total_price NUMERIC(14,2) GENERATED ALWAYS AS (planned_quantity * planned_unit_price) STORED,
    actual_total_price NUMERIC(14,2) NOT NULL DEFAULT 0 CHECK (actual_total_price >= 0),
    notes TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    UNIQUE (event_id, menu_item_id)
);

-- =========================================================
-- 7. Площадки
--    Постоянные данные площадки как справочника
-- =========================================================
CREATE TABLE venues (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    address TEXT NOT NULL,
    area NUMERIC(10,2) NOT NULL CHECK (area > 0),
    capacity INTEGER NOT NULL CHECK (capacity > 0),
    notes TEXT,
    created_by BIGINT NOT NULL REFERENCES users(id),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX ux_venues_name_address
    ON venues (LOWER(name), LOWER(address));

-- =========================================================
-- 8. Справочник оборудования
--    Оборудование существует отдельно от площадок
-- =========================================================
CREATE TABLE equipment_catalog (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    description TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- =========================================================
-- 9. Какое оборудование есть на конкретной площадке
--    Цена здесь НЕ хранится, цена идет в history-таблицу
-- =========================================================
CREATE TABLE venue_equipment (
    id BIGSERIAL PRIMARY KEY,
    venue_id BIGINT NOT NULL REFERENCES venues(id) ON DELETE CASCADE,
    equipment_id BIGINT NOT NULL REFERENCES equipment_catalog(id),
    is_available BOOLEAN NOT NULL DEFAULT TRUE,
    notes TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    UNIQUE (venue_id, equipment_id)
);

-- =========================================================
-- 10. История цены аренды площадки
--     Храним цену часа и залог во времени
-- =========================================================
CREATE TABLE venue_price_history (
    id BIGSERIAL PRIMARY KEY,
    venue_id BIGINT NOT NULL REFERENCES venues(id) ON DELETE CASCADE,
    price_per_hour NUMERIC(12,2) NOT NULL CHECK (price_per_hour >= 0),
    deposit NUMERIC(12,2) NOT NULL DEFAULT 0 CHECK (deposit >= 0),
    rent_hours NUMERIC(10,2) NOT NULL DEFAULT 0 CHECK (rent_hours >= 0),
    effective_from TIMESTAMP NOT NULL,
    effective_to TIMESTAMP,
    comment TEXT,
    changed_by BIGINT REFERENCES users(id),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    CHECK (effective_to IS NULL OR effective_to > effective_from)
);

-- У одной площадки может быть только одна "текущая" цена
CREATE UNIQUE INDEX ux_venue_price_history_current
    ON venue_price_history (venue_id)
    WHERE effective_to IS NULL;

-- Для быстрого поиска истории по площадке
CREATE INDEX idx_venue_price_history_lookup
    ON venue_price_history (venue_id, effective_from DESC);

-- =========================================================
-- 11. История цены оборудования на конкретной площадке
--     Цена разная на разных площадках
-- =========================================================
CREATE TABLE venue_equipment_price_history (
    id BIGSERIAL PRIMARY KEY,
    venue_equipment_id BIGINT NOT NULL REFERENCES venue_equipment(id) ON DELETE CASCADE,
    price NUMERIC(12,2) NOT NULL CHECK (price >= 0),
    effective_from TIMESTAMP NOT NULL,
    effective_to TIMESTAMP,
    comment TEXT,
    changed_by BIGINT REFERENCES users(id),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    CHECK (effective_to IS NULL OR effective_to > effective_from)
);

-- У одной записи venue_equipment может быть только одна "текущая" цена
CREATE UNIQUE INDEX ux_venue_equipment_price_history_current
    ON venue_equipment_price_history (venue_equipment_id)
    WHERE effective_to IS NULL;

-- Для быстрого поиска истории цены оборудования
CREATE INDEX idx_venue_equipment_price_history_lookup
    ON venue_equipment_price_history (venue_equipment_id, effective_from DESC);

-- =========================================================
-- 12. Площадка, выбранная для конкретного мероприятия
--     Здесь фиксируем snapshot условий на момент планирования
-- =========================================================
CREATE TABLE event_venues (
    id BIGSERIAL PRIMARY KEY,
    event_id BIGINT NOT NULL UNIQUE REFERENCES events(id) ON DELETE CASCADE,
    venue_id BIGINT NOT NULL REFERENCES venues(id),
    rent_date DATE NOT NULL,
    rent_hours NUMERIC(10,2) NOT NULL DEFAULT 0 CHECK (rent_hours >= 0),
    area_snapshot NUMERIC(10,2) NOT NULL CHECK (area_snapshot > 0),
    capacity_snapshot INTEGER NOT NULL CHECK (capacity_snapshot > 0),
    price_per_hour_snapshot NUMERIC(12,2) NOT NULL CHECK (price_per_hour_snapshot >= 0),
    deposit_snapshot NUMERIC(12,2) NOT NULL DEFAULT 0 CHECK (deposit_snapshot >= 0),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- =========================================================
-- 13. Оборудование площадки, выбранное для конкретного мероприятия
--     Здесь тоже фиксируем snapshot цены
-- =========================================================
CREATE TABLE event_venue_equipment (
    id BIGSERIAL PRIMARY KEY,
    event_venue_id BIGINT NOT NULL REFERENCES event_venues(id) ON DELETE CASCADE,
    equipment_id BIGINT NOT NULL REFERENCES equipment_catalog(id),
    quantity INTEGER NOT NULL DEFAULT 1 CHECK (quantity > 0),
    price_snapshot NUMERIC(12,2) NOT NULL CHECK (price_snapshot >= 0),
    total_price NUMERIC(14,2) GENERATED ALWAYS AS (quantity * price_snapshot) STORED,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    UNIQUE (event_venue_id, equipment_id)
);
