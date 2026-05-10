package venue

import (
	"context"
	"time"
)

type VenueRepository interface {
	CreateVenue(ctx context.Context, venue *Venue) error
	GetVenueByID(ctx context.Context, id int64) (*Venue, error)
	ListVenues(ctx context.Context, limit, offset int) ([]*Venue, error)
	UpdateVenue(ctx context.Context, venue *Venue) error
	DeleteVenue(ctx context.Context, id int64) error
}

type VenuePriceRepository interface {
	CreateVenuePrice(ctx context.Context, price *VenuePriceHistory) error
	GetVenuePriceByID(ctx context.Context, id int64) (*VenuePriceHistory, error)
	GetCurrentVenuePrice(ctx context.Context, venueID int64) (*VenuePriceHistory, error)
	ListVenuePriceHistory(ctx context.Context, venueID int64) ([]*VenuePriceHistory, error)
	UpdateVenuePrice(ctx context.Context, price *VenuePriceHistory) error
	ChangeVenuePrice(
		ctx context.Context,
		venueID int64,
		pricePerHour float64,
		deposit float64,
		effectiveFrom time.Time,
		changedBy *int64,
		comment *string,
	) (*VenuePriceHistory, error)
}

type EventVenueRepository interface {
	CreateEventVenue(ctx context.Context, item *EventVenue) error
	GetEventVenueByEventID(ctx context.Context, eventID int64) (*EventVenue, error)
	UpdateEventVenue(ctx context.Context, item *EventVenue) error
	DeleteEventVenue(ctx context.Context, id int64) error
}
