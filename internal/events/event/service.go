package event

import (
	"context"

	"myapp/internal/events/common"
	"myapp/pkg/logger"
)

type Service struct {
	repo EventRepository
	log  *logger.Logger
}

func NewService(repo EventRepository, log *logger.Logger) *Service {
	return &Service{
		repo: repo,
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
