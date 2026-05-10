package venue

import (
	"context"
	"time"

	"myapp/internal/events/common"
	"myapp/pkg/logger"
)

type Service struct {
	venueRepo      VenueRepository
	venuePriceRepo VenuePriceRepository
	eventVenueRepo EventVenueRepository
	log            *logger.Logger
}

func NewService(
	venueRepo VenueRepository,
	venuePriceRepo VenuePriceRepository,
	eventVenueRepo EventVenueRepository,
	log *logger.Logger,
) *Service {
	return &Service{
		venueRepo:      venueRepo,
		venuePriceRepo: venuePriceRepo,
		eventVenueRepo: eventVenueRepo,
		log: log.
			GetLoggerWithField("layer", "service").
			GetLoggerWithField("domain", "events").
			GetLoggerWithField("module", "venue"),
	}
}

// VENUES

func (s *Service) CreateVenue(ctx context.Context, item *Venue) error {
	if item == nil {
		return common.ErrVenueNil
	}
	if item.Name == "" {
		return common.ErrNameRequired
	}
	if item.Address == "" {
		return common.ErrVenueAddressRequired
	}
	if item.Area <= 0 {
		return common.ErrAreaMustBePositive
	}
	if item.Capacity <= 0 {
		return common.ErrCapacityMustBePositive
	}
	if item.CreatedBy <= 0 {
		return common.ErrCreatedByInvalid
	}

	s.log.WithField("venue_name", item.Name).Info("service create venue")
	return s.venueRepo.CreateVenue(ctx, item)
}

func (s *Service) GetVenueByID(ctx context.Context, id int64) (*Venue, error) {
	if id <= 0 {
		return nil, common.ErrVenueIDInvalid
	}
	return s.venueRepo.GetVenueByID(ctx, id)
}

func (s *Service) ListVenues(ctx context.Context, limit, offset int) ([]*Venue, error) {
	if limit < 0 {
		return nil, common.ErrInvalidLimit
	}
	if offset < 0 {
		return nil, common.ErrInvalidOffset
	}
	return s.venueRepo.ListVenues(ctx, limit, offset)
}

func (s *Service) UpdateVenue(ctx context.Context, item *Venue) error {
	if item == nil {
		return common.ErrVenueNil
	}
	if item.ID <= 0 {
		return common.ErrVenueIDInvalid
	}
	if item.Name == "" {
		return common.ErrNameRequired
	}
	if item.Address == "" {
		return common.ErrVenueAddressRequired
	}
	if item.Area <= 0 {
		return common.ErrAreaMustBePositive
	}
	if item.Capacity <= 0 {
		return common.ErrCapacityMustBePositive
	}

	s.log.WithField("venue_id", item.ID).Info("service update venue")
	return s.venueRepo.UpdateVenue(ctx, item)
}

func (s *Service) DeleteVenue(ctx context.Context, id int64) error {
	if id <= 0 {
		return common.ErrVenueIDInvalid
	}

	s.log.WithField("venue_id", id).Info("service delete venue")
	return s.venueRepo.DeleteVenue(ctx, id)
}

// VENUE PRICE HISTORY

func (s *Service) CreateVenuePrice(ctx context.Context, item *VenuePriceHistory) error {
	if item == nil {
		return common.ErrVenuePriceNil
	}
	if item.VenueID <= 0 {
		return common.ErrVenueIDInvalid
	}
	if item.PricePerHour < 0 {
		return common.ErrPriceNegative
	}
	if item.Deposit < 0 {
		return common.ErrDepositNegative
	}
	if item.RentHours < 0 {
		return common.ErrInvalidArgument
	}
	if item.EffectiveFrom.IsZero() {
		return common.ErrEffectiveFromRequired
	}
	if item.ChangedBy != nil && *item.ChangedBy <= 0 {
		return common.ErrChangedByInvalid
	}

	s.log.WithField("venue_id", item.VenueID).Info("service create venue price")
	return s.venuePriceRepo.CreateVenuePrice(ctx, item)
}

func (s *Service) GetVenuePriceByID(ctx context.Context, id int64) (*VenuePriceHistory, error) {
	if id <= 0 {
		return nil, common.ErrInvalidID
	}
	return s.venuePriceRepo.GetVenuePriceByID(ctx, id)
}

func (s *Service) GetCurrentVenuePrice(ctx context.Context, venueID int64) (*VenuePriceHistory, error) {
	if venueID <= 0 {
		return nil, common.ErrVenueIDInvalid
	}
	return s.venuePriceRepo.GetCurrentVenuePrice(ctx, venueID)
}

func (s *Service) ListVenuePriceHistory(ctx context.Context, venueID int64) ([]*VenuePriceHistory, error) {
	if venueID <= 0 {
		return nil, common.ErrVenueIDInvalid
	}
	return s.venuePriceRepo.ListVenuePriceHistory(ctx, venueID)
}

func (s *Service) UpdateVenuePrice(ctx context.Context, item *VenuePriceHistory) error {
	if item == nil {
		return common.ErrVenuePriceNil
	}
	if item.ID <= 0 {
		return common.ErrInvalidID
	}
	if item.VenueID <= 0 {
		return common.ErrVenueIDInvalid
	}
	if item.PricePerHour < 0 {
		return common.ErrPriceNegative
	}
	if item.Deposit < 0 {
		return common.ErrDepositNegative
	}
	if item.RentHours < 0 {
		return common.ErrInvalidArgument
	}
	if item.EffectiveFrom.IsZero() {
		return common.ErrEffectiveFromRequired
	}
	if item.EffectiveTo != nil && !item.EffectiveTo.After(item.EffectiveFrom) {
		return common.ErrInvalidArgument
	}
	if item.ChangedBy != nil && *item.ChangedBy <= 0 {
		return common.ErrChangedByInvalid
	}

	s.log.WithField("venue_price_id", item.ID).Info("service update venue price")
	return s.venuePriceRepo.UpdateVenuePrice(ctx, item)
}

func (s *Service) ChangeVenuePrice(
	ctx context.Context,
	venueID int64,
	pricePerHour float64,
	deposit float64,
	effectiveFrom time.Time,
	changedBy *int64,
	comment *string,
) (*VenuePriceHistory, error) {
	if venueID <= 0 {
		return nil, common.ErrVenueIDInvalid
	}
	if pricePerHour < 0 {
		return nil, common.ErrPriceNegative
	}
	if deposit < 0 {
		return nil, common.ErrDepositNegative
	}
	if effectiveFrom.IsZero() {
		return nil, common.ErrEffectiveFromRequired
	}
	if changedBy != nil && *changedBy <= 0 {
		return nil, common.ErrChangedByInvalid
	}

	s.log.WithField("venue_id", venueID).Info("service change venue price")
	return s.venuePriceRepo.ChangeVenuePrice(ctx, venueID, pricePerHour, deposit, effectiveFrom, changedBy, comment)
}

// EVENT VENUES

func (s *Service) CreateEventVenue(ctx context.Context, item *EventVenue) error {
	if item == nil {
		return common.ErrEventVenueNil
	}
	if item.EventID <= 0 {
		return common.ErrEventIDInvalid
	}
	if item.VenueID <= 0 {
		return common.ErrVenueIDInvalid
	}
	if item.RentDate.IsZero() {
		return common.ErrRentDateRequired
	}
	if item.RentHours < 0 {
		return common.ErrInvalidArgument
	}
	if item.AreaSnapshot <= 0 {
		return common.ErrAreaMustBePositive
	}
	if item.CapacitySnapshot <= 0 {
		return common.ErrCapacityMustBePositive
	}
	if item.PricePerHourSnapshot < 0 {
		return common.ErrPriceNegative
	}
	if item.DepositSnapshot < 0 {
		return common.ErrDepositNegative
	}

	s.log.WithField("event_id", item.EventID).Info("service create event venue")
	return s.eventVenueRepo.CreateEventVenue(ctx, item)
}

func (s *Service) GetEventVenueByEventID(ctx context.Context, eventID int64) (*EventVenue, error) {
	if eventID <= 0 {
		return nil, common.ErrEventIDInvalid
	}
	return s.eventVenueRepo.GetEventVenueByEventID(ctx, eventID)
}

func (s *Service) UpdateEventVenue(ctx context.Context, item *EventVenue) error {
	if item == nil {
		return common.ErrEventVenueNil
	}
	if item.ID <= 0 {
		return common.ErrEventVenueIDInvalid
	}
	if item.VenueID <= 0 {
		return common.ErrVenueIDInvalid
	}
	if item.RentDate.IsZero() {
		return common.ErrRentDateRequired
	}
	if item.RentHours < 0 {
		return common.ErrInvalidArgument
	}
	if item.AreaSnapshot <= 0 {
		return common.ErrAreaMustBePositive
	}
	if item.CapacitySnapshot <= 0 {
		return common.ErrCapacityMustBePositive
	}
	if item.PricePerHourSnapshot < 0 {
		return common.ErrPriceNegative
	}
	if item.DepositSnapshot < 0 {
		return common.ErrDepositNegative
	}

	s.log.WithField("event_venue_id", item.ID).Info("service update event venue")
	return s.eventVenueRepo.UpdateEventVenue(ctx, item)
}

func (s *Service) DeleteEventVenue(ctx context.Context, id int64) error {
	if id <= 0 {
		return common.ErrEventVenueIDInvalid
	}

	s.log.WithField("event_venue_id", id).Info("service delete event venue")
	return s.eventVenueRepo.DeleteEventVenue(ctx, id)
}
