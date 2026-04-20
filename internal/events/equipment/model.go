package equipment

import "time"

type Equipment struct {
	ID          int64
	Name        string
	Description *string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type VenueEquipment struct {
	ID          int64
	VenueID     int64
	EquipmentID int64
	IsAvailable bool
	Notes       *string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type VenueEquipmentPriceHistory struct {
	ID               int64
	VenueEquipmentID int64
	Price            float64
	EffectiveFrom    time.Time
	EffectiveTo      *time.Time
	Comment          *string
	ChangedBy        *int64
	CreatedAt        time.Time
}

type EventVenueEquipment struct {
	ID            int64
	EventVenueID  int64
	EquipmentID   int64
	Quantity      int
	PriceSnapshot float64
	TotalPrice    float64
	CreatedAt     time.Time
	UpdatedAt     time.Time
}
