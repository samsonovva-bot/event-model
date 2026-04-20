package equipment

import (
	"context"
	"time"

	"myapp/internal/events/common"
	"myapp/pkg/logger"
)

type Service struct {
	equipmentRepo           EquipmentRepository
	venueEquipmentRepo      VenueEquipmentRepository
	venueEquipmentPriceRepo VenueEquipmentPriceRepository
	eventVenueEquipmentRepo EventVenueEquipmentRepository
	log                     *logger.Logger
}

func NewService(
	equipmentRepo EquipmentRepository,
	venueEquipmentRepo VenueEquipmentRepository,
	venueEquipmentPriceRepo VenueEquipmentPriceRepository,
	eventVenueEquipmentRepo EventVenueEquipmentRepository,
	log *logger.Logger,
) *Service {
	return &Service{
		equipmentRepo:           equipmentRepo,
		venueEquipmentRepo:      venueEquipmentRepo,
		venueEquipmentPriceRepo: venueEquipmentPriceRepo,
		eventVenueEquipmentRepo: eventVenueEquipmentRepo,
		log: log.
			GetLoggerWithField("layer", "service").
			GetLoggerWithField("domain", "events").
			GetLoggerWithField("module", "equipment"),
	}
}

// EQUIPMENT CATALOG

func (s *Service) CreateEquipment(ctx context.Context, item *Equipment) error {
	if item == nil {
		return common.ErrEquipmentNil
	}
	if item.Name == "" {
		return common.ErrNameRequired
	}

	s.log.WithField("equipment_name", item.Name).Info("service create equipment")
	return s.equipmentRepo.CreateEquipment(ctx, item)
}

func (s *Service) GetEquipmentByID(ctx context.Context, id int64) (*Equipment, error) {
	if id <= 0 {
		return nil, common.ErrEquipmentIDInvalid
	}
	return s.equipmentRepo.GetEquipmentByID(ctx, id)
}

func (s *Service) ListEquipment(ctx context.Context, limit, offset int) ([]*Equipment, error) {
	if limit < 0 {
		return nil, common.ErrInvalidLimit
	}
	if offset < 0 {
		return nil, common.ErrInvalidOffset
	}
	return s.equipmentRepo.ListEquipment(ctx, limit, offset)
}

func (s *Service) UpdateEquipment(ctx context.Context, item *Equipment) error {
	if item == nil {
		return common.ErrEquipmentNil
	}
	if item.ID <= 0 {
		return common.ErrEquipmentIDInvalid
	}
	if item.Name == "" {
		return common.ErrNameRequired
	}

	s.log.WithField("equipment_id", item.ID).Info("service update equipment")
	return s.equipmentRepo.UpdateEquipment(ctx, item)
}

func (s *Service) DeleteEquipment(ctx context.Context, id int64) error {
	if id <= 0 {
		return common.ErrEquipmentIDInvalid
	}

	s.log.WithField("equipment_id", id).Info("service delete equipment")
	return s.equipmentRepo.DeleteEquipment(ctx, id)
}

// VENUE EQUIPMENT

func (s *Service) CreateVenueEquipment(ctx context.Context, item *VenueEquipment) error {
	if item == nil {
		return common.ErrVenueEquipmentNil
	}
	if item.VenueID <= 0 {
		return common.ErrVenueIDInvalid
	}
	if item.EquipmentID <= 0 {
		return common.ErrEquipmentIDInvalid
	}

	s.log.WithField("venue_id", item.VenueID).Info("service create venue equipment")
	return s.venueEquipmentRepo.CreateVenueEquipment(ctx, item)
}

func (s *Service) GetVenueEquipmentByID(ctx context.Context, id int64) (*VenueEquipment, error) {
	if id <= 0 {
		return nil, common.ErrVenueEquipmentIDInvalid
	}
	return s.venueEquipmentRepo.GetVenueEquipmentByID(ctx, id)
}

func (s *Service) ListVenueEquipment(ctx context.Context, venueID int64) ([]*VenueEquipment, error) {
	if venueID <= 0 {
		return nil, common.ErrVenueIDInvalid
	}
	return s.venueEquipmentRepo.ListVenueEquipment(ctx, venueID)
}

func (s *Service) UpdateVenueEquipment(ctx context.Context, item *VenueEquipment) error {
	if item == nil {
		return common.ErrVenueEquipmentNil
	}
	if item.ID <= 0 {
		return common.ErrVenueEquipmentIDInvalid
	}
	if item.VenueID <= 0 {
		return common.ErrVenueIDInvalid
	}
	if item.EquipmentID <= 0 {
		return common.ErrEquipmentIDInvalid
	}

	s.log.WithField("venue_equipment_id", item.ID).Info("service update venue equipment")
	return s.venueEquipmentRepo.UpdateVenueEquipment(ctx, item)
}

func (s *Service) DeleteVenueEquipment(ctx context.Context, id int64) error {
	if id <= 0 {
		return common.ErrVenueEquipmentIDInvalid
	}

	s.log.WithField("venue_equipment_id", id).Info("service delete venue equipment")
	return s.venueEquipmentRepo.DeleteVenueEquipment(ctx, id)
}

// VENUE EQUIPMENT PRICE HISTORY

func (s *Service) CreateVenueEquipmentPrice(ctx context.Context, item *VenueEquipmentPriceHistory) error {
	if item == nil {
		return common.ErrVenueEquipmentPriceNil
	}
	if item.VenueEquipmentID <= 0 {
		return common.ErrVenueEquipmentIDInvalid
	}
	if item.Price < 0 {
		return common.ErrPriceNegative
	}
	if item.EffectiveFrom.IsZero() {
		return common.ErrEffectiveFromRequired
	}
	if item.ChangedBy != nil && *item.ChangedBy <= 0 {
		return common.ErrChangedByInvalid
	}

	s.log.WithField("venue_equipment_id", item.VenueEquipmentID).Info("service create venue equipment price")
	return s.venueEquipmentPriceRepo.CreateVenueEquipmentPrice(ctx, item)
}

func (s *Service) GetCurrentVenueEquipmentPrice(ctx context.Context, venueEquipmentID int64) (*VenueEquipmentPriceHistory, error) {
	if venueEquipmentID <= 0 {
		return nil, common.ErrVenueEquipmentIDInvalid
	}
	return s.venueEquipmentPriceRepo.GetCurrentVenueEquipmentPrice(ctx, venueEquipmentID)
}

func (s *Service) ListVenueEquipmentPriceHistory(ctx context.Context, venueEquipmentID int64) ([]*VenueEquipmentPriceHistory, error) {
	if venueEquipmentID <= 0 {
		return nil, common.ErrVenueEquipmentIDInvalid
	}
	return s.venueEquipmentPriceRepo.ListVenueEquipmentPriceHistory(ctx, venueEquipmentID)
}

func (s *Service) ChangeVenueEquipmentPrice(
	ctx context.Context,
	venueEquipmentID int64,
	price float64,
	effectiveFrom time.Time,
	changedBy *int64,
	comment *string,
) (*VenueEquipmentPriceHistory, error) {
	if venueEquipmentID <= 0 {
		return nil, common.ErrVenueEquipmentIDInvalid
	}
	if price < 0 {
		return nil, common.ErrPriceNegative
	}
	if effectiveFrom.IsZero() {
		return nil, common.ErrEffectiveFromRequired
	}
	if changedBy != nil && *changedBy <= 0 {
		return nil, common.ErrChangedByInvalid
	}

	s.log.WithField("venue_equipment_id", venueEquipmentID).Info("service change venue equipment price")
	return s.venueEquipmentPriceRepo.ChangeVenueEquipmentPrice(ctx, venueEquipmentID, price, effectiveFrom, changedBy, comment)
}

// EVENT VENUE EQUIPMENT

func (s *Service) CreateEventVenueEquipment(ctx context.Context, item *EventVenueEquipment) error {
	if item == nil {
		return common.ErrEventVenueEquipmentNil
	}
	if item.EventVenueID <= 0 {
		return common.ErrEventVenueIDInvalid
	}
	if item.EquipmentID <= 0 {
		return common.ErrEquipmentIDInvalid
	}
	if item.Quantity <= 0 {
		return common.ErrQuantityMustBePositive
	}
	if item.PriceSnapshot < 0 {
		return common.ErrPriceNegative
	}
	if item.TotalPrice < 0 {
		return common.ErrPriceNegative
	}

	s.log.WithField("event_venue_id", item.EventVenueID).Info("service create event venue equipment")
	return s.eventVenueEquipmentRepo.CreateEventVenueEquipment(ctx, item)
}

func (s *Service) ListEventVenueEquipment(ctx context.Context, eventVenueID int64) ([]*EventVenueEquipment, error) {
	if eventVenueID <= 0 {
		return nil, common.ErrEventVenueIDInvalid
	}
	return s.eventVenueEquipmentRepo.ListEventVenueEquipment(ctx, eventVenueID)
}

func (s *Service) UpdateEventVenueEquipment(ctx context.Context, item *EventVenueEquipment) error {
	if item == nil {
		return common.ErrEventVenueEquipmentNil
	}
	if item.ID <= 0 {
		return common.ErrEventVenueEquipmentIDInvalid
	}
	if item.EventVenueID <= 0 {
		return common.ErrEventVenueIDInvalid
	}
	if item.EquipmentID <= 0 {
		return common.ErrEquipmentIDInvalid
	}
	if item.Quantity <= 0 {
		return common.ErrQuantityMustBePositive
	}
	if item.PriceSnapshot < 0 {
		return common.ErrPriceNegative
	}
	if item.TotalPrice < 0 {
		return common.ErrPriceNegative
	}

	s.log.WithField("event_venue_equipment_id", item.ID).Info("service update event venue equipment")
	return s.eventVenueEquipmentRepo.UpdateEventVenueEquipment(ctx, item)
}

func (s *Service) DeleteEventVenueEquipment(ctx context.Context, id int64) error {
	if id <= 0 {
		return common.ErrEventVenueEquipmentIDInvalid
	}

	s.log.WithField("event_venue_equipment_id", id).Info("service delete event venue equipment")
	return s.eventVenueEquipmentRepo.DeleteEventVenueEquipment(ctx, id)
}
