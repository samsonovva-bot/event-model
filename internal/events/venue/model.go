package venue

import "time"

type Venue struct {
	ID        int64
	Name      string
	Address   string
	Area      float64
	Capacity  int
	Notes     *string
	CreatedBy int64
	CreatedAt time.Time
	UpdatedAt time.Time
}

type VenuePriceHistory struct {
	ID            int64
	VenueID       int64
	PricePerHour  float64
	Deposit       float64
	RentHours     float64
	EffectiveFrom time.Time
	EffectiveTo   *time.Time
	Comment       *string
	ChangedBy     *int64
	CreatedAt     time.Time
}

type EventVenue struct {
	ID                   int64
	EventID              int64
	VenueID              int64
	RentDate             time.Time
	RentHours            float64
	AreaSnapshot         float64
	CapacitySnapshot     int
	PricePerHourSnapshot float64
	DepositSnapshot      float64
	CreatedAt            time.Time
	UpdatedAt            time.Time
}
