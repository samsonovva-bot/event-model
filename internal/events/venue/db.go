package venue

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

// VENUES

func (s *Store) CreateVenue(ctx context.Context, item *Venue) error {
	const q = `
		INSERT INTO venues (
			name, address, area, capacity, notes, created_by
		) VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at
	`

	return s.db.QueryRowContext(
		ctx,
		q,
		item.Name,
		item.Address,
		item.Area,
		item.Capacity,
		toNullString(item.Notes),
		item.CreatedBy,
	).Scan(&item.ID, &item.CreatedAt, &item.UpdatedAt)
}

func (s *Store) GetVenueByID(ctx context.Context, id int64) (*Venue, error) {
	const q = `
		SELECT id, name, address, area, capacity, notes, created_by, created_at, updated_at
		FROM venues
		WHERE id = $1
	`

	item := &Venue{}
	var notes sql.NullString

	err := s.db.QueryRowContext(ctx, q, id).Scan(
		&item.ID,
		&item.Name,
		&item.Address,
		&item.Area,
		&item.Capacity,
		&notes,
		&item.CreatedBy,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err != nil {
		return nil, mapDBError(err)
	}

	item.Notes = fromNullString(notes)
	return item, nil
}

func (s *Store) ListVenues(ctx context.Context, limit, offset int) ([]*Venue, error) {
	const q = `
		SELECT id, name, address, area, capacity, notes, created_by, created_at, updated_at
		FROM venues
		ORDER BY id DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := s.db.QueryContext(ctx, q, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]*Venue, 0, limit)
	for rows.Next() {
		item := &Venue{}
		var notes sql.NullString

		if err := rows.Scan(
			&item.ID,
			&item.Name,
			&item.Address,
			&item.Area,
			&item.Capacity,
			&notes,
			&item.CreatedBy,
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

func (s *Store) UpdateVenue(ctx context.Context, item *Venue) error {
	const q = `
		UPDATE venues
		SET
			name = $1,
			address = $2,
			area = $3,
			capacity = $4,
			notes = $5,
			updated_at = NOW()
		WHERE id = $6
		RETURNING updated_at
	`

	err := s.db.QueryRowContext(
		ctx,
		q,
		item.Name,
		item.Address,
		item.Area,
		item.Capacity,
		toNullString(item.Notes),
		item.ID,
	).Scan(&item.UpdatedAt)

	return mapDBError(err)
}

func (s *Store) DeleteVenue(ctx context.Context, id int64) error {
	const q = `DELETE FROM venues WHERE id = $1`

	res, err := s.db.ExecContext(ctx, q, id)
	if err != nil {
		return err
	}

	return rowsAffectedOrNotFound(res)
}

// VENUE PRICE HISTORY

func (s *Store) CreateVenuePrice(ctx context.Context, item *VenuePriceHistory) error {
	const q = `
		INSERT INTO venue_price_history (
			venue_id, price_per_hour, deposit, effective_from, effective_to, comment, changed_by
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at
	`

	return s.db.QueryRowContext(
		ctx,
		q,
		item.VenueID,
		item.PricePerHour,
		item.Deposit,
		item.EffectiveFrom,
		toNullTime(item.EffectiveTo),
		toNullString(item.Comment),
		toNullInt64(item.ChangedBy),
	).Scan(&item.ID, &item.CreatedAt)
}

func (s *Store) GetCurrentVenuePrice(ctx context.Context, venueID int64) (*VenuePriceHistory, error) {
	const q = `
		SELECT id, venue_id, price_per_hour, deposit, effective_from, effective_to, comment, changed_by, created_at
		FROM venue_price_history
		WHERE venue_id = $1 AND effective_to IS NULL
		ORDER BY effective_from DESC, id DESC
		LIMIT 1
	`

	item := &VenuePriceHistory{}
	var effectiveTo sql.NullTime
	var comment sql.NullString
	var changedBy sql.NullInt64

	err := s.db.QueryRowContext(ctx, q, venueID).Scan(
		&item.ID,
		&item.VenueID,
		&item.PricePerHour,
		&item.Deposit,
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

func (s *Store) ListVenuePriceHistory(ctx context.Context, venueID int64) ([]*VenuePriceHistory, error) {
	const q = `
		SELECT id, venue_id, price_per_hour, deposit, effective_from, effective_to, comment, changed_by, created_at
		FROM venue_price_history
		WHERE venue_id = $1
		ORDER BY effective_from DESC, id DESC
	`

	rows, err := s.db.QueryContext(ctx, q, venueID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]*VenuePriceHistory, 0)
	for rows.Next() {
		item := &VenuePriceHistory{}
		var effectiveTo sql.NullTime
		var comment sql.NullString
		var changedBy sql.NullInt64

		if err := rows.Scan(
			&item.ID,
			&item.VenueID,
			&item.PricePerHour,
			&item.Deposit,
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

func (s *Store) ChangeVenuePrice(
	ctx context.Context,
	venueID int64,
	pricePerHour float64,
	deposit float64,
	effectiveFrom time.Time,
	changedBy *int64,
	comment *string,
) (*VenuePriceHistory, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	const closeQ = `
		UPDATE venue_price_history
		SET effective_to = $2
		WHERE venue_id = $1 AND effective_to IS NULL
	`

	if _, err := tx.ExecContext(ctx, closeQ, venueID, effectiveFrom); err != nil {
		return nil, err
	}

	const insertQ = `
		INSERT INTO venue_price_history (
			venue_id, price_per_hour, deposit, effective_from, comment, changed_by
		) VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at
	`

	item := &VenuePriceHistory{
		VenueID:       venueID,
		PricePerHour:  pricePerHour,
		Deposit:       deposit,
		EffectiveFrom: effectiveFrom,
		Comment:       comment,
		ChangedBy:     changedBy,
	}

	if err := tx.QueryRowContext(
		ctx,
		insertQ,
		venueID,
		pricePerHour,
		deposit,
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

// EVENT VENUES

func (s *Store) CreateEventVenue(ctx context.Context, item *EventVenue) error {
	const q = `
		INSERT INTO event_venues (
			event_id, venue_id, rent_date, area_snapshot, capacity_snapshot, price_per_hour_snapshot, deposit_snapshot
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at, updated_at
	`

	return s.db.QueryRowContext(
		ctx,
		q,
		item.EventID,
		item.VenueID,
		item.RentDate,
		item.AreaSnapshot,
		item.CapacitySnapshot,
		item.PricePerHourSnapshot,
		item.DepositSnapshot,
	).Scan(&item.ID, &item.CreatedAt, &item.UpdatedAt)
}

func (s *Store) GetEventVenueByEventID(ctx context.Context, eventID int64) (*EventVenue, error) {
	const q = `
		SELECT id, event_id, venue_id, rent_date, area_snapshot, capacity_snapshot, price_per_hour_snapshot, deposit_snapshot, created_at, updated_at
		FROM event_venues
		WHERE event_id = $1
		LIMIT 1
	`

	item := &EventVenue{}
	err := s.db.QueryRowContext(ctx, q, eventID).Scan(
		&item.ID,
		&item.EventID,
		&item.VenueID,
		&item.RentDate,
		&item.AreaSnapshot,
		&item.CapacitySnapshot,
		&item.PricePerHourSnapshot,
		&item.DepositSnapshot,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err != nil {
		return nil, mapDBError(err)
	}

	return item, nil
}

func (s *Store) UpdateEventVenue(ctx context.Context, item *EventVenue) error {
	const q = `
		UPDATE event_venues
		SET
			venue_id = $1,
			rent_date = $2,
			area_snapshot = $3,
			capacity_snapshot = $4,
			price_per_hour_snapshot = $5,
			deposit_snapshot = $6,
			updated_at = NOW()
		WHERE id = $7
		RETURNING updated_at
	`

	err := s.db.QueryRowContext(
		ctx,
		q,
		item.VenueID,
		item.RentDate,
		item.AreaSnapshot,
		item.CapacitySnapshot,
		item.PricePerHourSnapshot,
		item.DepositSnapshot,
		item.ID,
	).Scan(&item.UpdatedAt)

	return mapDBError(err)
}

func (s *Store) DeleteEventVenue(ctx context.Context, id int64) error {
	const q = `DELETE FROM event_venues WHERE id = $1`

	res, err := s.db.ExecContext(ctx, q, id)
	if err != nil {
		return err
	}

	return rowsAffectedOrNotFound(res)
}
