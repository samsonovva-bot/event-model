package event

import (
	"context"
	"database/sql"
	"errors"

	"myapp/internal/events/common"
)

type Store struct {
	db   *sql.DB
	repo EventRepository
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) DB() *sql.DB {
	return s.db
}

func (s *Store) Ping(ctx context.Context) error {
	return s.db.PingContext(ctx)
}

func (s *Store) Close() error {
	return s.db.Close()
}

func mapDBError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return common.ErrNotFound
	}
	return err
}

func rowsAffectedOrNotFound(res sql.Result) error {
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return common.ErrNotFound
	}
	return nil
}

func toNullString(v *string) any {
	if v == nil {
		return nil
	}
	return *v
}

func fromNullString(v sql.NullString) *string {
	if !v.Valid {
		return nil
	}
	s := v.String
	return &s
}

func (s *Store) CreateEvent(ctx context.Context, event *Event) error {
	const q = `
		INSERT INTO events (
			name, event_date, author_id, release, population, public_url, is_public
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at, updated_at
	`

	return s.db.QueryRowContext(
		ctx,
		q,
		event.Name,
		event.EventDate,
		event.AuthorID,
		toNullString(event.Release),
		event.Population,
		toNullString(event.PublicURL),
		event.IsPublic,
	).Scan(&event.ID, &event.CreatedAt, &event.UpdatedAt)
}

func (s *Store) GetEventByID(ctx context.Context, id int64) (*Event, error) {
	const q = `
		SELECT id, name, event_date, author_id, release, population, public_url, is_public, created_at, updated_at
		FROM events
		WHERE id = $1
	`

	item := &Event{}
	var release sql.NullString
	var publicURL sql.NullString

	err := s.db.QueryRowContext(ctx, q, id).Scan(
		&item.ID,
		&item.Name,
		&item.EventDate,
		&item.AuthorID,
		&release,
		&item.Population,
		&publicURL,
		&item.IsPublic,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err != nil {
		return nil, mapDBError(err)
	}

	item.Release = fromNullString(release)
	item.PublicURL = fromNullString(publicURL)

	return item, nil
}

func (s *Store) ListEventsByAuthor(ctx context.Context, authorID int64, limit, offset int) ([]*Event, error) {
	const q = `
		SELECT id, name, event_date, author_id, release, population, public_url, is_public, created_at, updated_at
		FROM events
		WHERE author_id = $1
		ORDER BY event_date DESC, id DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := s.db.QueryContext(ctx, q, authorID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]*Event, 0, limit)
	for rows.Next() {
		item := &Event{}
		var release sql.NullString
		var publicURL sql.NullString

		if err := rows.Scan(
			&item.ID,
			&item.Name,
			&item.EventDate,
			&item.AuthorID,
			&release,
			&item.Population,
			&publicURL,
			&item.IsPublic,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return nil, err
		}

		item.Release = fromNullString(release)
		item.PublicURL = fromNullString(publicURL)
		out = append(out, item)
	}

	return out, rows.Err()
}

func (s *Store) UpdateEvent(ctx context.Context, event *Event) error {
	const q = `
		UPDATE events
		SET
			name = $1,
			event_date = $2,
			author_id = $3,
			release = $4,
			population = $5,
			public_url = $6,
			is_public = $7,
			updated_at = NOW()
		WHERE id = $8
		RETURNING updated_at
	`

	err := s.db.QueryRowContext(
		ctx,
		q,
		event.Name,
		event.EventDate,
		event.AuthorID,
		toNullString(event.Release),
		event.Population,
		toNullString(event.PublicURL),
		event.IsPublic,
		event.ID,
	).Scan(&event.UpdatedAt)

	return mapDBError(err)
}

func (s *Store) DeleteEvent(ctx context.Context, id int64) error {
	const q = `DELETE FROM events WHERE id = $1`

	res, err := s.db.ExecContext(ctx, q, id)
	if err != nil {
		return err
	}

	return rowsAffectedOrNotFound(res)
}
