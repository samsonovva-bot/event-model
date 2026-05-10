package event

import (
	"context"

	"myapp/internal/events/common"
	"myapp/pkg/logger"
)

type Service struct {
	repo                    EventRepository
	eventMenuItemRepo       EventMenuItemRepository
	eventItemIngredientRepo EventItemIngredientRepository
	log                     *logger.Logger
}

func NewService(repo EventRepository, eventMenuItemRepo EventMenuItemRepository, log *logger.Logger) *Service {
	return &Service{
		repo:                    repo,
		eventMenuItemRepo:       eventMenuItemRepo,
		eventItemIngredientRepo: repo.(EventItemIngredientRepository),
		log: log.
			GetLoggerWithField("layer", "service").
			GetLoggerWithField("domain", "events").
			GetLoggerWithField("module", "event"),
	}
}

func (s *Service) CreateEvent(ctx context.Context, event *Event) error {
	if event == nil {
		return common.ErrEventNil
	}
	if event.Name == "" {
		return common.ErrNameRequired
	}
	if event.AuthorID <= 0 {
		return common.ErrAuthorIDInvalid
	}
	if event.EventDate.IsZero() {
		return common.ErrEventDateRequired
	}
	if event.Population < 0 {
		return common.ErrPopulationNegative
	}
	if event.TeamCount < 0 {
		return common.ErrInvalidArgument
	}
	if event.PricingMinGuests < 0 {
		return common.ErrInvalidArgument
	}

	s.log.WithField("event_name", event.Name).Info("service create event")
	return s.repo.CreateEvent(ctx, event)
}

func (s *Service) GetEventByID(ctx context.Context, id int64) (*Event, error) {
	if id <= 0 {
		return nil, common.ErrEventIDInvalid
	}

	return s.repo.GetEventByID(ctx, id)
}

func (s *Service) ListEventsByAuthor(ctx context.Context, authorID int64, limit, offset int) ([]*Event, error) {
	if authorID <= 0 {
		return nil, common.ErrAuthorIDInvalid
	}
	if limit < 0 {
		return nil, common.ErrInvalidLimit
	}
	if offset < 0 {
		return nil, common.ErrInvalidOffset
	}

	return s.repo.ListEventsByAuthor(ctx, authorID, limit, offset)
}

func (s *Service) UpdateEvent(ctx context.Context, event *Event) error {
	if event == nil {
		return common.ErrEventNil
	}
	if event.ID <= 0 {
		return common.ErrEventIDInvalid
	}
	if event.Name == "" {
		return common.ErrNameRequired
	}
	if event.AuthorID <= 0 {
		return common.ErrAuthorIDInvalid
	}
	if event.EventDate.IsZero() {
		return common.ErrEventDateRequired
	}
	if event.Population < 0 {
		return common.ErrPopulationNegative
	}
	if event.TeamCount < 0 {
		return common.ErrInvalidArgument
	}
	if event.PricingMinGuests < 0 {
		return common.ErrInvalidArgument
	}

	s.log.WithField("event_id", event.ID).Info("service update event")
	return s.repo.UpdateEvent(ctx, event)
}

func (s *Service) DeleteEvent(ctx context.Context, id int64) error {
	if id <= 0 {
		return common.ErrEventIDInvalid
	}

	s.log.WithField("event_id", id).Info("service delete event")
	return s.repo.DeleteEvent(ctx, id)
}

func (s *Service) CreateEventMenuItem(ctx context.Context, item *EventMenuItem) error {
	if err := validateEventMenuItem(item, false); err != nil {
		return err
	}

	s.log.WithField("event_id", item.EventID).Info("service create event menu item")
	return s.eventMenuItemRepo.CreateEventMenuItem(ctx, item)
}

func (s *Service) ListEventMenuItems(ctx context.Context, eventID int64) ([]*EventMenuItem, error) {
	if eventID <= 0 {
		return nil, common.ErrEventIDInvalid
	}

	return s.eventMenuItemRepo.ListEventMenuItems(ctx, eventID)
}

func (s *Service) UpdateEventMenuItem(ctx context.Context, item *EventMenuItem) error {
	if err := validateEventMenuItem(item, true); err != nil {
		return err
	}

	s.log.WithField("event_menu_item_id", item.ID).Info("service update event menu item")
	return s.eventMenuItemRepo.UpdateEventMenuItem(ctx, item)
}

func (s *Service) DeleteEventMenuItem(ctx context.Context, id int64) error {
	if id <= 0 {
		return common.ErrInvalidID
	}

	s.log.WithField("event_menu_item_id", id).Info("service delete event menu item")
	return s.eventMenuItemRepo.DeleteEventMenuItem(ctx, id)
}

func (s *Service) UpsertEventItemIngredient(ctx context.Context, item *EventItemIngredient) error {
	if err := validateEventItemIngredient(item); err != nil {
		return err
	}

	return s.eventItemIngredientRepo.UpsertEventItemIngredient(ctx, item)
}

func (s *Service) ListEventItemIngredientsByEventMenuItem(ctx context.Context, eventMenuItemID int64) ([]*EventItemIngredient, error) {
	if eventMenuItemID <= 0 {
		return nil, common.ErrInvalidID
	}

	return s.eventItemIngredientRepo.ListEventItemIngredientsByEventMenuItem(ctx, eventMenuItemID)
}

func (s *Service) ListEventItemIngredientsByEvent(ctx context.Context, eventID int64) ([]*EventItemIngredient, error) {
	if eventID <= 0 {
		return nil, common.ErrEventIDInvalid
	}

	return s.eventItemIngredientRepo.ListEventItemIngredientsByEvent(ctx, eventID)
}

func (s *Service) DeleteEventItemIngredient(ctx context.Context, id int64) error {
	if id <= 0 {
		return common.ErrInvalidID
	}

	return s.eventItemIngredientRepo.DeleteEventItemIngredient(ctx, id)
}

func validateEventMenuItem(item *EventMenuItem, requireID bool) error {
	if item == nil {
		return common.ErrNilValue
	}
	if requireID && item.ID <= 0 {
		return common.ErrInvalidID
	}
	if item.EventID <= 0 {
		return common.ErrEventIDInvalid
	}
	if item.MenuItemID <= 0 {
		return common.ErrMenuItemIDInvalid
	}
	if item.PlannedQuantity < 0 || item.ActualQuantity < 0 {
		return common.ErrInvalidArgument
	}
	if item.PlannedUnitPrice < 0 || item.ActualUnitPrice < 0 {
		return common.ErrPriceNegative
	}
	if item.PlannedTotalPrice < 0 || item.ActualTotalPrice < 0 {
		return common.ErrPriceNegative
	}

	return nil
}

func validateEventItemIngredient(item *EventItemIngredient) error {
	if item == nil {
		return common.ErrNilValue
	}
	if item.EventMenuItemID <= 0 || item.IngredientID <= 0 {
		return common.ErrInvalidID
	}
	if item.PlannedQuantity < 0 || item.PlannedUnitPrice < 0 || item.PlannedTotal < 0 {
		return common.ErrInvalidArgument
	}
	if item.ActualQuantity < 0 || item.ActualUnitPrice < 0 || item.ActualTotal < 0 {
		return common.ErrInvalidArgument
	}

	return nil
}
