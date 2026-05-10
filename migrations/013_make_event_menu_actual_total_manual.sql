-- Фактическая итоговая стоимость позиции меню мероприятия вводится пользователем вручную.
-- Поэтому actual_total_price не должна быть generated column.
DO $$
BEGIN
    IF EXISTS (
        SELECT 1
        FROM pg_attribute
        WHERE attrelid = 'event_menu_items'::regclass
          AND attname = 'actual_total_price'
          AND attgenerated <> ''
    ) THEN
        ALTER TABLE event_menu_items
        ALTER COLUMN actual_total_price DROP EXPRESSION;
    END IF;
END $$;

ALTER TABLE event_menu_items
ALTER COLUMN actual_total_price SET DEFAULT 0;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conrelid = 'event_menu_items'::regclass
          AND conname = 'event_menu_items_actual_total_price_nonnegative'
    ) THEN
        ALTER TABLE event_menu_items
        ADD CONSTRAINT event_menu_items_actual_total_price_nonnegative
        CHECK (actual_total_price >= 0);
    END IF;
END $$;
