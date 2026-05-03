package menu

import "time"

type Ingredient struct {
	ID              int64
	Name            string
	Unit            string
	PackageQuantity float64
	PackagePrice    float64
	CurrentPrice    float64
	ProductURL      *string
	IsActive        bool
	CreatedBy       int64
	Status          string
	ApprovedBy      *int64
	ApprovedAt      *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time

	IsUsed     bool
    UsageCount int
}

type MenuItem struct {
	ID           int64
	Name         string
	ItemType     string
	CategoryID   int64
	RecipeText   *string
	Unit         string
	CurrentPrice float64
	ProductURL   *string
	Description  *string
	IsActive     bool
	CreatedBy    int64
	Status       string
	ApprovedBy   *int64
	ApprovedAt   *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type MenuItemIngredient struct {
	ID           int64
	MenuItemID   int64
	IngredientID int64
	Quantity     float64
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type MenuCategory struct {
	ID        int64
	Name      string
	Slug      string
	Is_active bool
	CreatedAt time.Time
	UpdatedAt time.Time
}
