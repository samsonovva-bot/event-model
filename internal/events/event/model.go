package event

import "time"

type Event struct {
	ID         int64
	Name       string
	EventDate  time.Time
	AuthorID   int64
	Release    *string
	Population int
	PublicURL  *string
	IsPublic   bool
	CreatedAt  time.Time
	UpdatedAt  time.Time
}
