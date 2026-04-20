package menu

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

// INGREDIENTS

func (s *Store) CreateIngredient(ctx context.Context, item *Ingredient) error {
	const q = `
		INSERT INTO ingredients (
			name, unit, current_price, product_url, is_active, created_by, status, approved_by, approved_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, created_at, updated_at
	`

	return s.db.QueryRowContext(
		ctx,
		q,
		item.Name,
		item.Unit,
		item.CurrentPrice,
		toNullString(item.ProductURL),
		item.IsActive,
		item.CreatedBy,
		item.Status,
		toNullInt64(item.ApprovedBy),
		toNullTime(item.ApprovedAt),
	).Scan(&item.ID, &item.CreatedAt, &item.UpdatedAt)
}

func (s *Store) GetIngredientByID(ctx context.Context, id int64) (*Ingredient, error) {
	const q = `
		SELECT id, name, unit, current_price, product_url, is_active, created_by, status, approved_by, approved_at, created_at, updated_at
		FROM ingredients
		WHERE id = $1
	`

	item := &Ingredient{}
	var productURL sql.NullString
	var approvedBy sql.NullInt64
	var approvedAt sql.NullTime

	err := s.db.QueryRowContext(ctx, q, id).Scan(
		&item.ID,
		&item.Name,
		&item.Unit,
		&item.CurrentPrice,
		&productURL,
		&item.IsActive,
		&item.CreatedBy,
		&item.Status,
		&approvedBy,
		&approvedAt,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err != nil {
		return nil, mapDBError(err)
	}

	item.ProductURL = fromNullString(productURL)
	item.ApprovedBy = fromNullInt64(approvedBy)
	item.ApprovedAt = fromNullTime(approvedAt)

	return item, nil
}

func (s *Store) ListIngredients(ctx context.Context, limit, offset int) ([]*Ingredient, error) {
	const q = `
		SELECT id, name, unit, current_price, product_url, is_active, created_by, status, approved_by, approved_at, created_at, updated_at
		FROM ingredients
		ORDER BY id DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := s.db.QueryContext(ctx, q, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]*Ingredient, 0, limit)
	for rows.Next() {
		item := &Ingredient{}
		var productURL sql.NullString
		var approvedBy sql.NullInt64
		var approvedAt sql.NullTime

		if err := rows.Scan(
			&item.ID,
			&item.Name,
			&item.Unit,
			&item.CurrentPrice,
			&productURL,
			&item.IsActive,
			&item.CreatedBy,
			&item.Status,
			&approvedBy,
			&approvedAt,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return nil, err
		}

		item.ProductURL = fromNullString(productURL)
		item.ApprovedBy = fromNullInt64(approvedBy)
		item.ApprovedAt = fromNullTime(approvedAt)
		out = append(out, item)
	}

	return out, rows.Err()
}

func (s *Store) UpdateIngredient(ctx context.Context, item *Ingredient) error {
	const q = `
		UPDATE ingredients
		SET
			name = $1,
			unit = $2,
			current_price = $3,
			product_url = $4,
			is_active = $5,
			status = $6,
			approved_by = $7,
			approved_at = $8,
			updated_at = NOW()
		WHERE id = $9
		RETURNING updated_at
	`

	err := s.db.QueryRowContext(
		ctx,
		q,
		item.Name,
		item.Unit,
		item.CurrentPrice,
		toNullString(item.ProductURL),
		item.IsActive,
		item.Status,
		toNullInt64(item.ApprovedBy),
		toNullTime(item.ApprovedAt),
		item.ID,
	).Scan(&item.UpdatedAt)

	return mapDBError(err)
}

func (s *Store) DeleteIngredient(ctx context.Context, id int64) error {
	const q = `DELETE FROM ingredients WHERE id = $1`

	res, err := s.db.ExecContext(ctx, q, id)
	if err != nil {
		return err
	}

	return rowsAffectedOrNotFound(res)
}

// MENU ITEMS

func (s *Store) CreateMenuItem(ctx context.Context, item *MenuItem) error {
	const q = `
		INSERT INTO menu_items (
			name, item_type, unit, current_price, product_url, description,
			is_active, created_by, status, approved_by, approved_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id, created_at, updated_at
	`

	return s.db.QueryRowContext(
		ctx,
		q,
		item.Name,
		item.ItemType,
		item.Unit,
		item.CurrentPrice,
		toNullString(item.ProductURL),
		toNullString(item.Description),
		item.IsActive,
		item.CreatedBy,
		item.Status,
		toNullInt64(item.ApprovedBy),
		toNullTime(item.ApprovedAt),
	).Scan(&item.ID, &item.CreatedAt, &item.UpdatedAt)
}

func (s *Store) GetMenuItemByID(ctx context.Context, id int64) (*MenuItem, error) {
	const q = `
		SELECT id, name, item_type, unit, current_price, product_url, description,
		       is_active, created_by, status, approved_by, approved_at, created_at, updated_at
		FROM menu_items
		WHERE id = $1
	`

	item := &MenuItem{}
	var productURL sql.NullString
	var description sql.NullString
	var approvedBy sql.NullInt64
	var approvedAt sql.NullTime

	err := s.db.QueryRowContext(ctx, q, id).Scan(
		&item.ID,
		&item.Name,
		&item.ItemType,
		&item.Unit,
		&item.CurrentPrice,
		&productURL,
		&description,
		&item.IsActive,
		&item.CreatedBy,
		&item.Status,
		&approvedBy,
		&approvedAt,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err != nil {
		return nil, mapDBError(err)
	}

	item.ProductURL = fromNullString(productURL)
	item.Description = fromNullString(description)
	item.ApprovedBy = fromNullInt64(approvedBy)
	item.ApprovedAt = fromNullTime(approvedAt)

	return item, nil
}

func (s *Store) ListMenuItems(ctx context.Context, limit, offset int) ([]*MenuItem, error) {
	const q = `
		SELECT id, name, item_type, unit, current_price, product_url, description,
		       is_active, created_by, status, approved_by, approved_at, created_at, updated_at
		FROM menu_items
		ORDER BY id DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := s.db.QueryContext(ctx, q, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]*MenuItem, 0, limit)
	for rows.Next() {
		item := &MenuItem{}
		var productURL sql.NullString
		var description sql.NullString
		var approvedBy sql.NullInt64
		var approvedAt sql.NullTime

		if err := rows.Scan(
			&item.ID,
			&item.Name,
			&item.ItemType,
			&item.Unit,
			&item.CurrentPrice,
			&productURL,
			&description,
			&item.IsActive,
			&item.CreatedBy,
			&item.Status,
			&approvedBy,
			&approvedAt,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return nil, err
		}

		item.ProductURL = fromNullString(productURL)
		item.Description = fromNullString(description)
		item.ApprovedBy = fromNullInt64(approvedBy)
		item.ApprovedAt = fromNullTime(approvedAt)

		out = append(out, item)
	}

	return out, rows.Err()
}

func (s *Store) UpdateMenuItem(ctx context.Context, item *MenuItem) error {
	const q = `
		UPDATE menu_items
		SET
			name = $1,
			item_type = $2,
			unit = $3,
			current_price = $4,
			product_url = $5,
			description = $6,
			is_active = $7,
			status = $8,
			approved_by = $9,
			approved_at = $10,
			updated_at = NOW()
		WHERE id = $11
		RETURNING updated_at
	`

	err := s.db.QueryRowContext(
		ctx,
		q,
		item.Name,
		item.ItemType,
		item.Unit,
		item.CurrentPrice,
		toNullString(item.ProductURL),
		toNullString(item.Description),
		item.IsActive,
		item.Status,
		toNullInt64(item.ApprovedBy),
		toNullTime(item.ApprovedAt),
		item.ID,
	).Scan(&item.UpdatedAt)

	return mapDBError(err)
}

func (s *Store) DeleteMenuItem(ctx context.Context, id int64) error {
	const q = `DELETE FROM menu_items WHERE id = $1`

	res, err := s.db.ExecContext(ctx, q, id)
	if err != nil {
		return err
	}

	return rowsAffectedOrNotFound(res)
}

// MENU ITEM INGREDIENTS

func (s *Store) AddMenuItemIngredient(ctx context.Context, item *MenuItemIngredient) error {
	const q = `
		INSERT INTO menu_item_ingredients (
			menu_item_id, ingredient_id, quantity
		) VALUES ($1, $2, $3)
		RETURNING id, created_at, updated_at
	`

	return s.db.QueryRowContext(
		ctx,
		q,
		item.MenuItemID,
		item.IngredientID,
		item.Quantity,
	).Scan(&item.ID, &item.CreatedAt, &item.UpdatedAt)
}

func (s *Store) ListMenuItemIngredients(ctx context.Context, menuItemID int64) ([]*MenuItemIngredient, error) {
	const q = `
		SELECT id, menu_item_id, ingredient_id, quantity, created_at, updated_at
		FROM menu_item_ingredients
		WHERE menu_item_id = $1
		ORDER BY id ASC
	`

	rows, err := s.db.QueryContext(ctx, q, menuItemID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]*MenuItemIngredient, 0)
	for rows.Next() {
		item := &MenuItemIngredient{}
		if err := rows.Scan(
			&item.ID,
			&item.MenuItemID,
			&item.IngredientID,
			&item.Quantity,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, item)
	}

	return out, rows.Err()
}

func (s *Store) DeleteMenuItemIngredient(ctx context.Context, id int64) error {
	const q = `DELETE FROM menu_item_ingredients WHERE id = $1`

	res, err := s.db.ExecContext(ctx, q, id)
	if err != nil {
		return err
	}

	return rowsAffectedOrNotFound(res)
}
