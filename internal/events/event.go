package events

import "time"

type ModerationStatus string

const (
	StatusDraft         ModerationStatus = "draft"
	StatusPendingReview ModerationStatus = "pending_review"
	StatusPublished     ModerationStatus = "published"
	StatusRejected      ModerationStatus = "rejected"
	StatusArchived      ModerationStatus = "archived"
)

type MenuCategory string

const (
	CategoryPizza  MenuCategory = "pizza"
	CategoryHotdog MenuCategory = "hotdog"
	CategoryDrink  MenuCategory = "drink"
	CategorySnack  MenuCategory = "snack"
	CategoryOther  MenuCategory = "other"
)

type MenuItemKind string

const (
	ItemKindPurchased MenuItemKind = "purchased"
	ItemKindRecipe    MenuItemKind = "recipe"
)

type Ingredient struct {
	ID           int64
	Name         string
	Unit         string
	CurrentPrice float64
	ProductURL   *string
	IsActive     bool
	CreatedBy    int64
	Status       ModerationStatus
	ApprovedBy   *int64
	ApprovedAt   *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type MenuItem struct {
	ID           int64
	Name         string
	Category     MenuCategory
	ItemKind     MenuItemKind
	Description  *string
	Unit         string
	CurrentPrice float64
	ProductURL   *string
	IsActive     bool
	CreatedBy    int64
	Status       ModerationStatus
	ApprovedBy   *int64
	ApprovedAt   *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type Recipe struct {
	ID         int64
	MenuItemID int64
	Notes      *string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type RecipeItem struct {
	ID           int64
	RecipeID     int64
	IngredientID int64
	QtyPerUnit   float64
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type Event struct {
	ID         int64
	Name       string
	EventDate  time.Time
	AuthorID   int64
	Release    bool
	Population int
	PublicURL  *string
	IsPublic   bool
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type EventMenuItem struct {
	ID               int64
	EventID          int64
	MenuItemID       int64
	GuestsCount      int
	PlannedQuantity  float64
	PlannedUnitPrice float64
	PlannedTotal     float64
	FactQuantity     *float64
	FactUnitPrice    *float64
	FactTotal        *float64
	Notes            *string
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type EventItemIngredient struct {
	ID               int64
	EventMenuItemID  int64
	IngredientID     int64
	PlannedQuantity  float64
	PlannedUnitPrice float64
	PlannedTotal     float64
	FactQuantity     *float64
	FactUnitPrice    *float64
	FactTotal        *float64
	CreatedAt        time.Time
	UpdatedAt        time.Time
}
