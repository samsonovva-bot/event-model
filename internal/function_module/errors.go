package functionmodule

import "errors"

var (
	ErrPopulationRequired     = errors.New("population must be greater than 0")
	ErrTeamCountInvalid       = errors.New("team count must be greater than or equal to 0")
	ErrEventIDInvalid         = errors.New("event id must be greater than 0")
	ErrCategoryPlanRequired   = errors.New("category plan is required")
	ErrCategoryQuantityNeeded = errors.New("category total quantity must be greater than 0")
	ErrManualQuantityRequired = errors.New("manual quantity is required")
	ErrMenuItemNameRequired   = errors.New("menu item name is required")
	ErrMenuCategoryRequired   = errors.New("menu item category is required")
	ErrPriceInvalid           = errors.New("price must be greater than or equal to 0")
	ErrRecipeIngredientsEmpty = errors.New("recipe item must have ingredients")
	ErrIngredientInvalid      = errors.New("ingredient data is invalid")
	ErrPaidGuestsInvalid      = errors.New("paid guests must be greater than 0")
)
