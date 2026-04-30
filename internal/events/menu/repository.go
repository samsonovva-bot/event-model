package menu

import "context"

type IngredientRepository interface {
	CreateIngredient(ctx context.Context, ingredient *Ingredient) error
	GetIngredientByID(ctx context.Context, id int64) (*Ingredient, error)
	GetIngredientByName(ctx context.Context, name string) (*Ingredient, error)
	ListIngredients(ctx context.Context, limit, offset int) ([]*Ingredient, error)
	UpdateIngredient(ctx context.Context, ingredient *Ingredient) error
	DeleteIngredient(ctx context.Context, id int64) error
}

type MenuItemRepository interface {
	CreateMenuItem(ctx context.Context, item *MenuItem) error
	GetMenuItemByID(ctx context.Context, id int64) (*MenuItem, error)
	ListMenuItems(ctx context.Context, limit, offset int) ([]*MenuItem, error)
	UpdateMenuItem(ctx context.Context, item *MenuItem) error
	DeleteMenuItem(ctx context.Context, id int64) error
	CreateMenuItemWithIngredients(ctx context.Context, item *MenuItem, ingredients []*MenuItemIngredient) error
	UpdateMenuItemWithIngredients(ctx context.Context, item *MenuItem, ingredients []*MenuItemIngredient) error
}

type MenuItemIngredientRepository interface {
	AddMenuItemIngredient(ctx context.Context, item *MenuItemIngredient) error
	ListMenuItemIngredients(ctx context.Context, menuItemID int64) ([]*MenuItemIngredient, error)
	DeleteMenuItemIngredient(ctx context.Context, id int64) error
}

type MenuCategoryRepository interface {
	CreateMenuCategory(ctx context.Context, category *MenuCategory) error
	GetMenuCategoryByID(ctx context.Context, id int64) (*MenuCategory, error)
	GetMenuCategoryByName(ctx context.Context, name string) (*MenuCategory, error)
	GetMenuCategoryBySlug(ctx context.Context, slug string) (*MenuCategory, error)
	ListMenuCategories(ctx context.Context, limit, offset int) ([]*MenuCategory, error)
	UpdateMenuCategory(ctx context.Context, category *MenuCategory) error
	DeleteMenuCategory(ctx context.Context, id int64) error
}
