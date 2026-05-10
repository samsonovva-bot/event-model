package event

import (
	"context"
	"database/sql"
	"errors"

	"myapp/internal/events/common"

	"github.com/jackc/pgconn"
	"github.com/jackc/pgx/v4"
	"github.com/jackc/pgx/v4/pgxpool"
)

type Store struct {
	db *pgxpool.Pool
}

func NewStore(db *pgxpool.Pool) *Store {
	return &Store{db: db}
}

func (s *Store) DB() *pgxpool.Pool {
	return s.db
}

func (s *Store) Ping(ctx context.Context) error {
	return s.db.Ping(ctx)
}

func (s *Store) Close() {
	s.db.Close()
}

func mapDBError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return common.ErrNotFound
	}
	return err
}

func rowsAffectedOrNotFound(tag pgconn.CommandTag) error {
	if tag.RowsAffected() == 0 {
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
			name, event_date, author_id, release, population, team_members_count, pricing_min_guests, public_url, is_public
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, created_at, updated_at
	`

	return s.db.QueryRow(
		ctx,
		q,
		event.Name,
		event.EventDate,
		event.AuthorID,
		toNullString(event.Release),
		event.Population,
		event.TeamCount,
		event.PricingMinGuests,
		toNullString(event.PublicURL),
		event.IsPublic,
	).Scan(&event.ID, &event.CreatedAt, &event.UpdatedAt)
}

func (s *Store) GetEventByID(ctx context.Context, id int64) (*Event, error) {
	const q = `
		SELECT id, name, event_date, author_id, release, population, team_members_count, pricing_min_guests, public_url, is_public, created_at, updated_at
		FROM events
		WHERE id = $1
	`

	item := &Event{}
	var release sql.NullString
	var publicURL sql.NullString

	err := s.db.QueryRow(ctx, q, id).Scan(
		&item.ID,
		&item.Name,
		&item.EventDate,
		&item.AuthorID,
		&release,
		&item.Population,
		&item.TeamCount,
		&item.PricingMinGuests,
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
		SELECT id, name, event_date, author_id, release, population, team_members_count, pricing_min_guests, public_url, is_public, created_at, updated_at
		FROM events
		WHERE author_id = $1
		ORDER BY event_date DESC, id DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := s.db.Query(ctx, q, authorID, limit, offset)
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
			&item.TeamCount,
			&item.PricingMinGuests,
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
			team_members_count = $6,
			pricing_min_guests = $7,
			public_url = $8,
			is_public = $9,
			updated_at = NOW()
		WHERE id = $10
		RETURNING updated_at
	`

	err := s.db.QueryRow(
		ctx,
		q,
		event.Name,
		event.EventDate,
		event.AuthorID,
		toNullString(event.Release),
		event.Population,
		event.TeamCount,
		event.PricingMinGuests,
		toNullString(event.PublicURL),
		event.IsPublic,
		event.ID,
	).Scan(&event.UpdatedAt)

	return mapDBError(err)
}

func (s *Store) DeleteEvent(ctx context.Context, id int64) error {
	const q = `DELETE FROM events WHERE id = $1`

	res, err := s.db.Exec(ctx, q, id)
	if err != nil {
		return err
	}

	return rowsAffectedOrNotFound(res)
}

func (s *Store) CreateEventMenuItem(ctx context.Context, item *EventMenuItem) error {
	const q = `
		INSERT INTO event_menu_items (
			event_id,
			menu_item_id,
			planned_quantity,
			actual_quantity,
			planned_unit_price,
			actual_unit_price,
			actual_total_price,
			notes
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING
			id,
			planned_total_price,
			actual_total_price,
			created_at,
			updated_at
	`

	return s.db.QueryRow(
		ctx,
		q,
		item.EventID,
		item.MenuItemID,
		item.PlannedQuantity,
		item.ActualQuantity,
		item.PlannedUnitPrice,
		item.ActualUnitPrice,
		item.ActualTotalPrice,
		toNullString(item.Notes),
	).Scan(
		&item.ID,
		&item.PlannedTotalPrice,
		&item.ActualTotalPrice,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
}

func (s *Store) ListEventMenuItems(ctx context.Context, eventID int64) ([]*EventMenuItem, error) {
	const q = `
		SELECT
			id,
			event_id,
			menu_item_id,
			planned_quantity,
			actual_quantity,
			planned_unit_price,
			actual_unit_price,
			planned_total_price,
			actual_total_price,
			notes,
			created_at,
			updated_at
		FROM event_menu_items
		WHERE event_id = $1
		ORDER BY id
	`

	rows, err := s.db.Query(ctx, q, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]*EventMenuItem, 0)
	for rows.Next() {
		item := &EventMenuItem{}
		var notes sql.NullString

		if err := rows.Scan(
			&item.ID,
			&item.EventID,
			&item.MenuItemID,
			&item.PlannedQuantity,
			&item.ActualQuantity,
			&item.PlannedUnitPrice,
			&item.ActualUnitPrice,
			&item.PlannedTotalPrice,
			&item.ActualTotalPrice,
			&notes,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return nil, err
		}

		item.Notes = fromNullString(notes)
		out = append(out, item)
	}

	return out, rows.Err()
}

func (s *Store) UpdateEventMenuItem(ctx context.Context, item *EventMenuItem) error {
	const q = `
		UPDATE event_menu_items
		SET
			event_id = $1,
			menu_item_id = $2,
			planned_quantity = $3,
			actual_quantity = $4,
			planned_unit_price = $5,
			actual_unit_price = $6,
			actual_total_price = $7,
			notes = $8,
			updated_at = NOW()
		WHERE id = $9
		RETURNING
			planned_total_price,
			actual_total_price,
			updated_at
	`

	err := s.db.QueryRow(
		ctx,
		q,
		item.EventID,
		item.MenuItemID,
		item.PlannedQuantity,
		item.ActualQuantity,
		item.PlannedUnitPrice,
		item.ActualUnitPrice,
		item.ActualTotalPrice,
		toNullString(item.Notes),
		item.ID,
	).Scan(
		&item.PlannedTotalPrice,
		&item.ActualTotalPrice,
		&item.UpdatedAt,
	)

	return mapDBError(err)
}

func (s *Store) DeleteEventMenuItem(ctx context.Context, id int64) error {
	const q = `DELETE FROM event_menu_items WHERE id = $1`

	res, err := s.db.Exec(ctx, q, id)
	if err != nil {
		return err
	}

	return rowsAffectedOrNotFound(res)
}

func (s *Store) UpsertEventItemIngredient(ctx context.Context, item *EventItemIngredient) error {
	const q = `
		INSERT INTO event_item_ingredients (
			event_menu_item_id,
			ingredient_id,
			planned_quantity,
			planned_unit_price,
			planned_total,
			actual_quantity,
			actual_unit_price,
			actual_total,
			notes
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (event_menu_item_id, ingredient_id)
		DO UPDATE SET
			planned_quantity = EXCLUDED.planned_quantity,
			planned_unit_price = EXCLUDED.planned_unit_price,
			planned_total = EXCLUDED.planned_total,
			actual_quantity = EXCLUDED.actual_quantity,
			actual_unit_price = EXCLUDED.actual_unit_price,
			actual_total = EXCLUDED.actual_total,
			notes = EXCLUDED.notes,
			updated_at = NOW()
		RETURNING id, created_at, updated_at
	`

	return s.db.QueryRow(
		ctx,
		q,
		item.EventMenuItemID,
		item.IngredientID,
		item.PlannedQuantity,
		item.PlannedUnitPrice,
		item.PlannedTotal,
		item.ActualQuantity,
		item.ActualUnitPrice,
		item.ActualTotal,
		toNullString(item.Notes),
	).Scan(&item.ID, &item.CreatedAt, &item.UpdatedAt)
}

func (s *Store) ListEventItemIngredientsByEventMenuItem(ctx context.Context, eventMenuItemID int64) ([]*EventItemIngredient, error) {
	const q = `
		SELECT id, event_menu_item_id, ingredient_id, planned_quantity, planned_unit_price, planned_total,
			actual_quantity, actual_unit_price, actual_total, notes, created_at, updated_at
		FROM event_item_ingredients
		WHERE event_menu_item_id = $1
		ORDER BY id
	`

	return s.listEventItemIngredients(ctx, q, eventMenuItemID)
}

func (s *Store) ListEventItemIngredientsByEvent(ctx context.Context, eventID int64) ([]*EventItemIngredient, error) {
	const q = `
		SELECT eii.id, eii.event_menu_item_id, eii.ingredient_id, eii.planned_quantity, eii.planned_unit_price, eii.planned_total,
			eii.actual_quantity, eii.actual_unit_price, eii.actual_total, eii.notes, eii.created_at, eii.updated_at
		FROM event_item_ingredients eii
		JOIN event_menu_items emi ON emi.id = eii.event_menu_item_id
		WHERE emi.event_id = $1
		ORDER BY eii.id
	`

	return s.listEventItemIngredients(ctx, q, eventID)
}

func (s *Store) listEventItemIngredients(ctx context.Context, q string, arg any) ([]*EventItemIngredient, error) {
	rows, err := s.db.Query(ctx, q, arg)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]*EventItemIngredient, 0)
	for rows.Next() {
		item := &EventItemIngredient{}
		var notes sql.NullString
		if err := rows.Scan(
			&item.ID,
			&item.EventMenuItemID,
			&item.IngredientID,
			&item.PlannedQuantity,
			&item.PlannedUnitPrice,
			&item.PlannedTotal,
			&item.ActualQuantity,
			&item.ActualUnitPrice,
			&item.ActualTotal,
			&notes,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return nil, err
		}
		item.Notes = fromNullString(notes)
		out = append(out, item)
	}

	return out, rows.Err()
}

func (s *Store) DeleteEventItemIngredient(ctx context.Context, id int64) error {
	const q = `DELETE FROM event_item_ingredients WHERE id = $1`

	res, err := s.db.Exec(ctx, q, id)
	if err != nil {
		return err
	}

	return rowsAffectedOrNotFound(res)
}
