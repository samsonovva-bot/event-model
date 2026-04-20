package event

import (
	"context"
	"errors"
)

var ErrNotFound = errors.New("repository: not found")

type EventRepository interface {
	CreateEvent(ctx context.Context, event *Event) error
	GetEventByID(ctx context.Context, id int64) (*Event, error)
	ListEventsByAuthor(ctx context.Context, authorID int64, limit, offset int) ([]*Event, error)
	UpdateEvent(ctx context.Context, event *Event) error
	DeleteEvent(ctx context.Context, id int64) error
}
