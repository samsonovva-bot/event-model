CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    age INTEGER NOT NULL,
    email TEXT NOT NULL UNIQUE,
    phone TEXT NOT NULL,
    quantity_event INTEGER NOT NULL DEFAULT 0,
    experience INTEGER NOT NULL DEFAULT 0,
    role TEXT NOT NULL DEFAULT 'user'
        CHECK (role IN ('admin', 'moderator', 'user')),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE ingredients (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    unit TEXT NOT NULL DEFAULT 'pcs',
    current_price NUMERIC(12,2) NOT NULL DEFAULT 0,
    product_url TEXT,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_by BIGINT NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending_review'
        CHECK (status IN ('draft', 'pending_review', 'published', 'rejected', 'archived')),
    approved_by BIGINT,
    approved_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_ingredients_created_by
        FOREIGN KEY (created_by)
        REFERENCES users(id)
        ON DELETE RESTRICT,

    CONSTRAINT fk_ingredients_approved_by
        FOREIGN KEY (approved_by)
        REFERENCES users(id)
        ON DELETE SET NULL
);

CREATE TABLE menu_items (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    category TEXT NOT NULL
        CHECK (category IN ('pizza', 'hotdog', 'drink', 'snack', 'other')),
    item_kind TEXT NOT NULL
        CHECK (item_kind IN ('purchased', 'recipe')),
    description TEXT,
    unit TEXT NOT NULL DEFAULT 'pcs',
    current_price NUMERIC(12,2) NOT NULL DEFAULT 0,
    product_url TEXT,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_by BIGINT NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending_review'
        CHECK (status IN ('draft', 'pending_review', 'published', 'rejected', 'archived')),
    approved_by BIGINT,
    approved_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_menu_items_created_by
        FOREIGN KEY (created_by)
        REFERENCES users(id)
        ON DELETE RESTRICT,

    CONSTRAINT fk_menu_items_approved_by
        FOREIGN KEY (approved_by)
        REFERENCES users(id)
        ON DELETE SET NULL
);

CREATE TABLE recipes (
    id BIGSERIAL PRIMARY KEY,
    menu_item_id BIGINT NOT NULL UNIQUE,
    notes TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_recipes_menu_item
        FOREIGN KEY (menu_item_id)
        REFERENCES menu_items(id)
        ON DELETE CASCADE
);

CREATE TABLE recipe_items (
    id BIGSERIAL PRIMARY KEY,
    recipe_id BIGINT NOT NULL,
    ingredient_id BIGINT NOT NULL,
    qty_per_unit NUMERIC(12,3) NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_recipe_items_recipe
        FOREIGN KEY (recipe_id)
        REFERENCES recipes(id)
        ON DELETE CASCADE,

    CONSTRAINT fk_recipe_items_ingredient
        FOREIGN KEY (ingredient_id)
        REFERENCES ingredients(id)
        ON DELETE RESTRICT,

    CONSTRAINT uq_recipe_items_recipe_ingredient
        UNIQUE (recipe_id, ingredient_id)
);

CREATE TABLE events (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    event_date TIMESTAMP NOT NULL,
    author_id BIGINT NOT NULL,
    release BOOLEAN NOT NULL DEFAULT FALSE,
    population INTEGER NOT NULL DEFAULT 0,
    public_url TEXT,
    is_public BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_events_author
        FOREIGN KEY (author_id)
        REFERENCES users(id)
        ON DELETE RESTRICT
);

CREATE TABLE event_menu_items (
    id BIGSERIAL PRIMARY KEY,
    event_id BIGINT NOT NULL,
    menu_item_id BIGINT NOT NULL,
    guests_count INTEGER NOT NULL DEFAULT 0,
    planned_quantity NUMERIC(12,3) NOT NULL DEFAULT 0,
    planned_unit_price NUMERIC(12,2) NOT NULL DEFAULT 0,
    planned_total NUMERIC(12,2) NOT NULL DEFAULT 0,
    fact_quantity NUMERIC(12,3),
    fact_unit_price NUMERIC(12,2),
    fact_total NUMERIC(12,2),
    notes TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_event_menu_items_event
        FOREIGN KEY (event_id)
        REFERENCES events(id)
        ON DELETE CASCADE,

    CONSTRAINT fk_event_menu_items_menu_item
        FOREIGN KEY (menu_item_id)
        REFERENCES menu_items(id)
        ON DELETE RESTRICT,

    CONSTRAINT uq_event_menu_items_event_menu_item
        UNIQUE (event_id, menu_item_id)
);

CREATE TABLE event_item_ingredients (
    id BIGSERIAL PRIMARY KEY,
    event_menu_item_id BIGINT NOT NULL,
    ingredient_id BIGINT NOT NULL,
    planned_quantity NUMERIC(12,3) NOT NULL DEFAULT 0,
    planned_unit_price NUMERIC(12,2) NOT NULL DEFAULT 0,
    planned_total NUMERIC(12,2) NOT NULL DEFAULT 0,
    fact_quantity NUMERIC(12,3),
    fact_unit_price NUMERIC(12,2),
    fact_total NUMERIC(12,2),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_event_item_ingredients_event_menu_item
        FOREIGN KEY (event_menu_item_id)
        REFERENCES event_menu_items(id)
        ON DELETE CASCADE,

    CONSTRAINT fk_event_item_ingredients_ingredient
        FOREIGN KEY (ingredient_id)
        REFERENCES ingredients(id)
        ON DELETE RESTRICT,

    CONSTRAINT uq_event_item_ingredients_event_menu_item_ingredient
        UNIQUE (event_menu_item_id, ingredient_id)
);

CREATE INDEX idx_users_role ON users(role);
CREATE INDEX idx_ingredients_status ON ingredients(status);
CREATE INDEX idx_menu_items_category ON menu_items(category);
CREATE INDEX idx_menu_items_status ON menu_items(status);
CREATE INDEX idx_events_author_id ON events(author_id);
CREATE INDEX idx_events_is_public ON events(is_public);
CREATE INDEX idx_event_menu_items_event_id ON event_menu_items(event_id);
CREATE INDEX idx_recipe_items_recipe_id ON recipe_items(recipe_id);
CREATE INDEX idx_event_item_ingredients_event_menu_item_id
    ON event_item_ingredients(event_menu_item_id);