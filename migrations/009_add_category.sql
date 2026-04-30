CREATE TABLE menu_categories (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    slug TEXT NOT NULL UNIQUE,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

INSERT INTO menu_categories (name, slug)
VALUES
    ('Другое', 'other'),
    ('Пицца', 'pizza'),
    ('Хот-доги', 'hotdog'),
    ('Напитки', 'drink')
ON CONFLICT (slug) DO NOTHING;

ALTER TABLE menu_items
ADD COLUMN category_id BIGINT;

UPDATE menu_items
SET category_id = (
    SELECT id
    FROM menu_categories
    WHERE slug = 'other'
)
WHERE category_id IS NULL;

ALTER TABLE menu_items
ALTER COLUMN category_id SET NOT NULL;

ALTER TABLE menu_items
ADD CONSTRAINT fk_menu_items_category
FOREIGN KEY (category_id)
REFERENCES menu_categories(id)
ON DELETE RESTRICT;

CREATE INDEX idx_menu_items_category_id
ON menu_items(category_id);