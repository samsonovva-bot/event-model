-- Добавляем текст рецепта в menu_items
ALTER TABLE menu_items
ADD COLUMN recipe_text TEXT;

-- Комментарий для ясности
COMMENT ON COLUMN menu_items.recipe_text IS 'Текст рецепта для позиций с item_type = recipe';