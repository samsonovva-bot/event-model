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

type EventMenuItemRepository interface {
	CreateEventMenuItem(ctx context.Context, item *EventMenuItem) error
	ListEventMenuItems(ctx context.Context, eventID int64) ([]*EventMenuItem, error)
	UpdateEventMenuItem(ctx context.Context, item *EventMenuItem) error
	DeleteEventMenuItem(ctx context.Context, id int64) error
}

type EventItemIngredientRepository interface {
	UpsertEventItemIngredient(ctx context.Context, item *EventItemIngredient) error
	ListEventItemIngredientsByEventMenuItem(ctx context.Context, eventMenuItemID int64) ([]*EventItemIngredient, error)
	ListEventItemIngredientsByEvent(ctx context.Context, eventID int64) ([]*EventItemIngredient, error)
	DeleteEventItemIngredient(ctx context.Context, id int64) error
}
