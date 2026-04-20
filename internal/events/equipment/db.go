package equipment

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"myapp/internal/events/common"
)

type Store struct {
	db *sql.DB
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

func toNullInt64(v *int64) any {
	if v == nil {
		return nil
	}
	return *v
}

func toNullTime(v *time.Time) any {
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

func fromNullInt64(v sql.NullInt64) *int64 {
	if !v.Valid {
		return nil
	}
	n := v.Int64
	return &n
}

func fromNullTime(v sql.NullTime) *time.Time {
	if !v.Valid {
		return nil
	}
	t := v.Time
	return &t
}

// EQUIPMENT CATALOG

func (s *Store) CreateEquipment(ctx context.Context, item *Equipment) error {
	const q = `
		INSERT INTO equipment_catalog (
			name, description
		) VALUES ($1, $2)
		RETURNING id, created_at, updated_at
	`

	return s.db.QueryRowContext(
		ctx,
		q,
		item.Name,
		toNullString(item.Description),
	).Scan(&item.ID, &item.CreatedAt, &item.UpdatedAt)
}

func (s *Store) GetEquipmentByID(ctx context.Context, id int64) (*Equipment, error) {
	const q = `
		SELECT id, name, description, created_at, updated_at
		FROM equipment_catalog
		WHERE id = $1
	`

	item := &Equipment{}
	var description sql.NullString

	err := s.db.QueryRowContext(ctx, q, id).Scan(
		&item.ID,
		&item.Name,
		&description,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err != nil {
		return nil, mapDBError(err)
	}

	item.Description = fromNullString(description)
	return item, nil
}

func (s *Store) ListEquipment(ctx context.Context, limit, offset int) ([]*Equipment, error) {
	const q = `
		SELECT id, name, description, created_at, updated_at
		FROM equipment_catalog
		ORDER BY id DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := s.db.QueryContext(ctx, q, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]*Equipment, 0, limit)
	for rows.Next() {
		item := &Equipment{}
		var description sql.NullString

		if err := rows.Scan(
			&item.ID,
			&item.Name,
			&description,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return nil, err
		}

		item.Description = fromNullString(description)
		out = append(out, item)
	}

	return out, rows.Err()
}

func (s *Store) UpdateEquipment(ctx context.Context, item *Equipment) error {
	const q = `
		UPDATE equipment_catalog
		SET
			name = $1,
			description = $2,
			updated_at = NOW()
		WHERE id = $3
		RETURNING updated_at
	`

	err := s.db.QueryRowContext(
		ctx,
		q,
		item.Name,
		toNullString(item.Description),
		item.ID,
	).Scan(&item.UpdatedAt)

	return mapDBError(err)
}

func (s *Store) DeleteEquipment(ctx context.Context, id int64) error {
	const q = `DELETE FROM equipment_catalog WHERE id = $1`

	res, err := s.db.ExecContext(ctx, q, id)
	if err != nil {
		return err
	}

	return rowsAffectedOrNotFound(res)
}

// VENUE EQUIPMENT

func (s *Store) CreateVenueEquipment(ctx context.Context, item *VenueEquipment) error {
	const q = `
		INSERT INTO venue_equipment (
			venue_id, equipment_id, is_available, notes
		) VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at
	`

	return s.db.QueryRowContext(
		ctx,
		q,
		item.VenueID,
		item.EquipmentID,
		item.IsAvailable,
		toNullString(item.Notes),
	).Scan(&item.ID, &item.CreatedAt, &item.UpdatedAt)
}

func (s *Store) GetVenueEquipmentByID(ctx context.Context, id int64) (*VenueEquipment, error) {
	const q = `
		SELECT id, venue_id, equipment_id, is_available, notes, created_at, updated_at
		FROM venue_equipment
		WHERE id = $1
	`

	item := &VenueEquipment{}
	var notes sql.NullString

	err := s.db.QueryRowContext(ctx, q, id).Scan(
		&item.ID,
		&item.VenueID,
		&item.EquipmentID,
		&item.IsAvailable,
		&notes,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err != nil {
		return nil, mapDBError(err)
	}

	item.Notes = fromNullString(notes)
	return item, nil
}

func (s *Store) ListVenueEquipment(ctx context.Context, venueID int64) ([]*VenueEquipment, error) {
	const q = `
		SELECT id, venue_id, equipment_id, is_available, notes, created_at, updated_at
		FROM venue_equipment
		WHERE venue_id = $1
		ORDER BY id ASC
	`

	rows, err := s.db.QueryContext(ctx, q, venueID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]*VenueEquipment, 0)
	for rows.Next() {
		item := &VenueEquipment{}
		var notes sql.NullString

		if err := rows.Scan(
			&item.ID,
			&item.VenueID,
			&item.EquipmentID,
			&item.IsAvailable,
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

func (s *Store) UpdateVenueEquipment(ctx context.Context, item *VenueEquipment) error {
	const q = `
		UPDATE venue_equipment
		SET
			equipment_id = $1,
			is_available = $2,
			notes = $3,
			updated_at = NOW()
		WHERE id = $4
		RETURNING updated_at
	`

	err := s.db.QueryRowContext(
		ctx,
		q,
		item.EquipmentID,
		item.IsAvailable,
		toNullString(item.Notes),
		item.ID,
	).Scan(&item.UpdatedAt)

	return mapDBError(err)
}

func (s *Store) DeleteVenueEquipment(ctx context.Context, id int64) error {
	const q = `DELETE FROM venue_equipment WHERE id = $1`

	res, err := s.db.ExecContext(ctx, q, id)
	if err != nil {
		return err
	}

	return rowsAffectedOrNotFound(res)
}

// VENUE EQUIPMENT PRICE HISTORY

func (s *Store) CreateVenueEquipmentPrice(ctx context.Context, item *VenueEquipmentPriceHistory) error {
	const q = `
		INSERT INTO venue_equipment_price_history (
			venue_equipment_id, price, effective_from, effective_to, comment, changed_by
		) VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at
	`

	return s.db.QueryRowContext(
		ctx,
		q,
		item.VenueEquipmentID,
		item.Price,
		item.EffectiveFrom,
		toNullTime(item.EffectiveTo),
		toNullString(item.Comment),
		toNullInt64(item.ChangedBy),
	).Scan(&item.ID, &item.CreatedAt)
}

func (s *Store) GetCurrentVenueEquipmentPrice(ctx context.Context, venueEquipmentID int64) (*VenueEquipmentPriceHistory, error) {
	const q = `
		SELECT id, venue_equipment_id, price, effective_from, effective_to, comment, changed_by, created_at
		FROM venue_equipment_price_history
		WHERE venue_equipment_id = $1 AND effective_to IS NULL
		ORDER BY effective_from DESC, id DESC
		LIMIT 1
	`

	item := &VenueEquipmentPriceHistory{}
	var effectiveTo sql.NullTime
	var comment sql.NullString
	var changedBy sql.NullInt64

	err := s.db.QueryRowContext(ctx, q, venueEquipmentID).Scan(
		&item.ID,
		&item.VenueEquipmentID,
		&item.Price,
		&item.EffectiveFrom,
		&effectiveTo,
		&comment,
		&changedBy,
		&item.CreatedAt,
	)
	if err != nil {
		return nil, mapDBError(err)
	}

	item.EffectiveTo = fromNullTime(effectiveTo)
	item.Comment = fromNullString(comment)
	item.ChangedBy = fromNullInt64(changedBy)

	return item, nil
}

func (s *Store) ListVenueEquipmentPriceHistory(ctx context.Context, venueEquipmentID int64) ([]*VenueEquipmentPriceHistory, error) {
	const q = `
		SELECT id, venue_equipment_id, price, effective_from, effective_to, comment, changed_by, created_at
		FROM venue_equipment_price_history
		WHERE venue_equipment_id = $1
		ORDER BY effective_from DESC, id DESC
	`

	rows, err := s.db.QueryContext(ctx, q, venueEquipmentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]*VenueEquipmentPriceHistory, 0)
	for rows.Next() {
		item := &VenueEquipmentPriceHistory{}
		var effectiveTo sql.NullTime
		var comment sql.NullString
		var changedBy sql.NullInt64

		if err := rows.Scan(
			&item.ID,
			&item.VenueEquipmentID,
			&item.Price,
			&item.EffectiveFrom,
			&effectiveTo,
			&comment,
			&changedBy,
			&item.CreatedAt,
		); err != nil {
			return nil, err
		}

		item.EffectiveTo = fromNullTime(effectiveTo)
		item.Comment = fromNullString(comment)
		item.ChangedBy = fromNullInt64(changedBy)

		out = append(out, item)
	}

	return out, rows.Err()
}

func (s *Store) ChangeVenueEquipmentPrice(
	ctx context.Context,
	venueEquipmentID int64,
	price float64,
	effectiveFrom time.Time,
	changedBy *int64,
	comment *string,
) (*VenueEquipmentPriceHistory, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	const closeQ = `
		UPDATE venue_equipment_price_history
		SET effective_to = $2
		WHERE venue_equipment_id = $1 AND effective_to IS NULL
	`

	if _, err := tx.ExecContext(ctx, closeQ, venueEquipmentID, effectiveFrom); err != nil {
		return nil, err
	}

	const insertQ = `
		INSERT INTO venue_equipment_price_history (
			venue_equipment_id, price, effective_from, comment, changed_by
		) VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at
	`

	item := &VenueEquipmentPriceHistory{
		VenueEquipmentID: venueEquipmentID,
		Price:            price,
		EffectiveFrom:    effectiveFrom,
		Comment:          comment,
		ChangedBy:        changedBy,
	}

	if err := tx.QueryRowContext(
		ctx,
		insertQ,
		venueEquipmentID,
		price,
		effectiveFrom,
		toNullString(comment),
		toNullInt64(changedBy),
	).Scan(&item.ID, &item.CreatedAt); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return item, nil
}

// EVENT VENUE EQUIPMENT

func (s *Store) CreateEventVenueEquipment(ctx context.Context, item *EventVenueEquipment) error {
	const q = `
		INSERT INTO event_venue_equipment (
			event_venue_id, equipment_id, quantity, price_snapshot, total_price
		) VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at
	`

	return s.db.QueryRowContext(
		ctx,
		q,
		item.EventVenueID,
		item.EquipmentID,
		item.Quantity,
		item.PriceSnapshot,
		item.TotalPrice,
	).Scan(&item.ID, &item.CreatedAt, &item.UpdatedAt)
}

func (s *Store) ListEventVenueEquipment(ctx context.Context, eventVenueID int64) ([]*EventVenueEquipment, error) {
	const q = `
		SELECT id, event_venue_id, equipment_id, quantity, price_snapshot, total_price, created_at, updated_at
		FROM event_venue_equipment
		WHERE event_venue_id = $1
		ORDER BY id ASC
	`

	rows, err := s.db.QueryContext(ctx, q, eventVenueID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]*EventVenueEquipment, 0)
	for rows.Next() {
		item := &EventVenueEquipment{}
		if err := rows.Scan(
			&item.ID,
			&item.EventVenueID,
			&item.EquipmentID,
			&item.Quantity,
			&item.PriceSnapshot,
			&item.TotalPrice,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, item)
	}

	return out, rows.Err()
}

func (s *Store) UpdateEventVenueEquipment(ctx context.Context, item *EventVenueEquipment) error {
	const q = `
		UPDATE event_venue_equipment
		SET
			equipment_id = $1,
			quantity = $2,
			price_snapshot = $3,
			total_price = $4,
			updated_at = NOW()
		WHERE id = $5
		RETURNING updated_at
	`

	err := s.db.QueryRowContext(
		ctx,
		q,
		item.EquipmentID,
		item.Quantity,
		item.PriceSnapshot,
		item.TotalPrice,
		item.ID,
	).Scan(&item.UpdatedAt)

	return mapDBError(err)
}

func (s *Store) DeleteEventVenueEquipment(ctx context.Context, id int64) error {
	const q = `DELETE FROM event_venue_equipment WHERE id = $1`

	res, err := s.db.ExecContext(ctx, q, id)
	if err != nil {
		return err
	}

	return rowsAffectedOrNotFound(res)
}
