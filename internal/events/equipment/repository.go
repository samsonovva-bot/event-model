package equipment

import (
	"context"
	"time"
)

type EquipmentRepository interface {
	CreateEquipment(ctx context.Context, equipment *Equipment) error
	GetEquipmentByID(ctx context.Context, id int64) (*Equipment, error)
	ListEquipment(ctx context.Context, limit, offset int) ([]*Equipment, error)
	UpdateEquipment(ctx context.Context, equipment *Equipment) error
	DeleteEquipment(ctx context.Context, id int64) error
}

type VenueEquipmentRepository interface {
	CreateVenueEquipment(ctx context.Context, item *VenueEquipment) error
	GetVenueEquipmentByID(ctx context.Context, id int64) (*VenueEquipment, error)
	ListVenueEquipment(ctx context.Context, venueID int64) ([]*VenueEquipment, error)
	UpdateVenueEquipment(ctx context.Context, item *VenueEquipment) error
	DeleteVenueEquipment(ctx context.Context, id int64) error
}

type VenueEquipmentPriceRepository interface {
	CreateVenueEquipmentPrice(ctx context.Context, price *VenueEquipmentPriceHistory) error
	GetCurrentVenueEquipmentPrice(ctx context.Context, venueEquipmentID int64) (*VenueEquipmentPriceHistory, error)
	ListVenueEquipmentPriceHistory(ctx context.Context, venueEquipmentID int64) ([]*VenueEquipmentPriceHistory, error)
	ChangeVenueEquipmentPrice(
		ctx context.Context,
		venueEquipmentID int64,
		price float64,
		effectiveFrom time.Time,
		changedBy *int64,
		comment *string,
	) (*VenueEquipmentPriceHistory, error)
}

type EventVenueEquipmentRepository interface {
	CreateEventVenueEquipment(ctx context.Context, item *EventVenueEquipment) error
	ListEventVenueEquipment(ctx context.Context, eventVenueID int64) ([]*EventVenueEquipment, error)
	UpdateEventVenueEquipment(ctx context.Context, item *EventVenueEquipment) error
	DeleteEventVenueEquipment(ctx context.Context, id int64) error
}
