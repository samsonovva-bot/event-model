package menu

import "context"

type IngredientRepository interface {
	CreateIngredient(ctx context.Context, ingredient *Ingredient) error
	GetIngredientByID(ctx context.Context, id int64) (*Ingredient, error)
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
}

type MenuItemIngredientRepository interface {
	AddMenuItemIngredient(ctx context.Context, item *MenuItemIngredient) error
	ListMenuItemIngredients(ctx context.Context, menuItemID int64) ([]*MenuItemIngredient, error)
	DeleteMenuItemIngredient(ctx context.Context, id int64) error
}
