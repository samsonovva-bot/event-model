package event

import "time"

type Event struct {
	ID               int64
	Name             string
	EventDate        time.Time
	AuthorID         int64
	Release          *string
	Population       int
	TeamCount        int
	PricingMinGuests int
	PublicURL        *string
	IsPublic         bool
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type EventMenuItem struct {
	ID                int64
	EventID           int64
	MenuItemID        int64
	PlannedQuantity   float64
	ActualQuantity    float64
	PlannedUnitPrice  float64
	ActualUnitPrice   float64
	PlannedTotalPrice float64
	ActualTotalPrice  float64
	Notes             *string
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type EventItemIngredient struct {
	ID               int64
	EventMenuItemID  int64
	IngredientID     int64
	PlannedQuantity  float64
	PlannedUnitPrice float64
	PlannedTotal     float64
	ActualQuantity   float64
	ActualUnitPrice  float64
	ActualTotal      float64
	Notes            *string
	CreatedAt        time.Time
	UpdatedAt        time.Time
}
