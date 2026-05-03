package menu

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"myapp/internal/events/common"

	"github.com/jackc/pgconn"
	"github.com/jackc/pgtype"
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
			name,
			unit,
			package_quantity,
			package_price,
			current_price,
			product_url,
			is_active,
			created_by,
			status,
			approved_by,
			approved_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id, created_at, updated_at
	`

	return s.db.QueryRow(
		ctx,
		q,
		item.Name,
		item.Unit,
		item.PackageQuantity,
		item.PackagePrice,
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
		SELECT
			id,
			name,
			unit,
			package_quantity,
			package_price,
			current_price,
			product_url,
			is_active,
			created_by,
			status,
			approved_by,
			approved_at,
			created_at,
			updated_at
		FROM ingredients
		WHERE id = $1
	`

	item := &Ingredient{}
	var productURL pgtype.Text
	var approvedBy pgtype.Int8
	var approvedAt pgtype.Timestamptz

	err := s.db.QueryRow(ctx, q, id).Scan(
		&item.ID,
		&item.Name,
		&item.Unit,
		&item.PackageQuantity,
		&item.PackagePrice,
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

	item.ProductURL = fromText(productURL)
	item.ApprovedBy = fromInt8(approvedBy)
	item.ApprovedAt = fromTimestamptz(approvedAt)

	return item, nil
}

func (s *Store) GetIngredientByName(ctx context.Context, name string) (*Ingredient, error) {
	const q = `SELECT
		id, name, unit, package_quantity, package_price, current_price, product_url,
		is_active, created_by, status, approved_by, approved_at, created_at, updated_at
	FROM ingredients
	WHERE LOWER(name) = LOWER($1)
	LIMIT 1`

	item := &Ingredient{}
	var productURL sql.NullString
	var approvedBy sql.NullInt64
	var approvedAt sql.NullTime

	err := s.db.QueryRow(ctx, q, name).Scan(
		&item.ID,
		&item.Name,
		&item.Unit,
		&item.PackageQuantity,
		&item.PackagePrice,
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
    SELECT
        i.id,
        i.name,
        i.unit,
        i.package_quantity,
        i.package_price,
        i.current_price,
        i.product_url,
        i.is_active,
        i.created_by,
        i.status,
        i.approved_by,
        i.approved_at,
        i.created_at,
        i.updated_at,
        COUNT(mii.id) AS usage_count
    FROM ingredients i
    LEFT JOIN menu_item_ingredients mii ON mii.ingredient_id = i.id
    GROUP BY
        i.id, i.name, i.unit, i.package_quantity, i.package_price, i.current_price,
        i.product_url, i.is_active, i.created_by, i.status, i.approved_by,
        i.approved_at, i.created_at, i.updated_at
    ORDER BY i.id DESC
    LIMIT $1 OFFSET $2
    `

    rows, err := s.db.Query(ctx, q, limit, offset)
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
            &item.PackageQuantity,
            &item.PackagePrice,
            &item.CurrentPrice,
            &productURL,
            &item.IsActive,
            &item.CreatedBy,
            &item.Status,
            &approvedBy,
            &approvedAt,
            &item.CreatedAt,
            &item.UpdatedAt,
            &item.UsageCount,
        ); err != nil {
            return nil, err
        }

        item.ProductURL = fromNullString(productURL)
        item.ApprovedBy = fromNullInt64(approvedBy)
        item.ApprovedAt = fromNullTime(approvedAt)
        item.IsUsed = item.UsageCount > 0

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
			package_quantity = $3,
			package_price = $4,
			current_price = $5,
			product_url = $6,
			is_active = $7,
			status = $8,
			approved_by = $9,
			approved_at = $10,
			updated_at = NOW()
		WHERE id = $11
		RETURNING updated_at
	`

	err := s.db.QueryRow(
		ctx,
		q,
		item.Name,
		item.Unit,
		item.PackageQuantity,
		item.PackagePrice,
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

	res, err := s.db.Exec(ctx, q, id)
	if err != nil {
		return err
	}

	return rowsAffectedOrNotFound(res)
}

// MENU ITEMS

func (s *Store) CreateMenuItem(ctx context.Context, item *MenuItem) error {
	const q = `INSERT INTO menu_items
		(name, category_id, item_type, recipe_text, unit, current_price, product_url, description, 
		 is_active, created_by, status, approved_by, approved_at)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
	RETURNING id, created_at, updated_at`

	return s.db.QueryRow(
		ctx, q,
		item.Name,                      // $1
		item.CategoryID,                // $2
		item.ItemType,                  // $3
		toNullString(item.RecipeText),  // $4
		item.Unit,                      // $5
		item.CurrentPrice,              // $6
		toNullString(item.ProductURL),  // $7
		toNullString(item.Description), // $8
		item.IsActive,                  // $9
		item.CreatedBy,                 // $10
		item.Status,                    // $11
		toNullInt64(item.ApprovedBy),   // $12
		toNullTime(item.ApprovedAt),    // $13
	).Scan(&item.ID, &item.CreatedAt, &item.UpdatedAt)
}

func (s *Store) GetMenuItemByID(ctx context.Context, id int64) (*MenuItem, error) {
	const q = `
SELECT
	id,
	name,
	category_id,
	item_type,
	recipe_text,
	unit,
	current_price,
	product_url,
	description,
	is_active,
	created_by,
	status,
	approved_by,
	approved_at,
	created_at,
	updated_at
FROM menu_items
WHERE id = $1
`

	item := &MenuItem{}
	var recipeText sql.NullString
	var productURL sql.NullString
	var description sql.NullString
	var approvedBy sql.NullInt64
	var approvedAt sql.NullTime

	err := s.db.QueryRow(ctx, q, id).Scan(
		&item.ID,
		&item.Name,
		&item.CategoryID,
		&item.ItemType,
		&recipeText,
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

	item.RecipeText = fromNullString(recipeText)
	item.ProductURL = fromNullString(productURL)
	item.Description = fromNullString(description)
	item.ApprovedBy = fromNullInt64(approvedBy)
	item.ApprovedAt = fromNullTime(approvedAt)

	return item, nil
}

func (s *Store) ListMenuItems(ctx context.Context, limit, offset int) ([]*MenuItem, error) {
	const q = `SELECT 
		id, name, category_id, item_type, recipe_text, unit, current_price, product_url, description,
		is_active, created_by, status, approved_by, approved_at, created_at, updated_at
	FROM menu_items
	ORDER BY id DESC
	LIMIT $1 OFFSET $2`

	rows, err := s.db.Query(ctx, q, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]*MenuItem, 0, limit)
	for rows.Next() {
		item := &MenuItem{}
		var recipeText sql.NullString
		var productURL sql.NullString
		var description sql.NullString
		var approvedBy sql.NullInt64
		var approvedAt sql.NullTime

		if err := rows.Scan(
			&item.ID,
			&item.Name,
			&item.CategoryID,
			&item.ItemType,
			&recipeText, // ← 5-й столбец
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

		item.RecipeText = fromNullString(recipeText)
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
	category_id = $2,
	item_type = $3,
	recipe_text = $4,
	unit = $5,
	current_price = $6,
	product_url = $7,
	description = $8,
	is_active = $9,
	status = $10,
	approved_by = $11,
	approved_at = $12,
	updated_at = NOW()
WHERE id = $13
RETURNING updated_at
`

	err := s.db.QueryRow(
		ctx,
		q,
		item.Name,
		item.CategoryID,
		item.ItemType,
		toNullString(item.RecipeText),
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

	res, err := s.db.Exec(ctx, q, id)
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

	return s.db.QueryRow(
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

	rows, err := s.db.Query(ctx, q, menuItemID)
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

	res, err := s.db.Exec(ctx, q, id)
	if err != nil {
		return err
	}

	return rowsAffectedOrNotFound(res)
}

// MENU CATEGORIES

func (s *Store) CreateMenuCategory(ctx context.Context, category *MenuCategory) error {
	const q = `
INSERT INTO menu_categories (
	name, slug, is_active
) VALUES ($1, $2, $3)
RETURNING id, created_at, updated_at
`
	return s.db.QueryRow(
		ctx,
		q,
		category.Name,
		category.Slug,
		category.Is_active,
	).Scan(&category.ID, &category.CreatedAt, &category.UpdatedAt)
}

func (s *Store) GetMenuCategoryByID(ctx context.Context, id int64) (*MenuCategory, error) {
	const q = `
SELECT id, name, slug, is_active, created_at, updated_at
FROM menu_categories
WHERE id = $1
`
	category := &MenuCategory{}
	err := s.db.QueryRow(ctx, q, id).Scan(
		&category.ID,
		&category.Name,
		&category.Slug,
		&category.Is_active,
		&category.CreatedAt,
		&category.UpdatedAt,
	)
	if err != nil {
		return nil, mapDBError(err)
	}

	return category, nil
}

func (s *Store) GetMenuCategoryByName(ctx context.Context, name string) (*MenuCategory, error) {
	const q = `
SELECT id, name, slug, is_active, created_at, updated_at
FROM menu_categories
WHERE LOWER(name) = LOWER($1)
LIMIT 1
`
	category := &MenuCategory{}
	err := s.db.QueryRow(ctx, q, name).Scan(
		&category.ID,
		&category.Name,
		&category.Slug,
		&category.Is_active,
		&category.CreatedAt,
		&category.UpdatedAt,
	)
	if err != nil {
		return nil, mapDBError(err)
	}

	return category, nil
}

func (s *Store) GetMenuCategoryBySlug(ctx context.Context, slug string) (*MenuCategory, error) {
	const q = `
SELECT id, name, slug, is_active, created_at, updated_at
FROM menu_categories
WHERE slug = $1
LIMIT 1
`
	category := &MenuCategory{}
	err := s.db.QueryRow(ctx, q, slug).Scan(
		&category.ID,
		&category.Name,
		&category.Slug,
		&category.Is_active,
		&category.CreatedAt,
		&category.UpdatedAt,
	)
	if err != nil {
		return nil, mapDBError(err)
	}

	return category, nil
}

func (s *Store) ListMenuCategories(ctx context.Context, limit, offset int) ([]*MenuCategory, error) {
	const q = `
SELECT id, name, slug, is_active, created_at, updated_at
FROM menu_categories
WHERE is_active = TRUE
ORDER BY name ASC
LIMIT $1 OFFSET $2
`
	rows, err := s.db.Query(ctx, q, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]*MenuCategory, 0, limit)
	for rows.Next() {
		category := &MenuCategory{}
		if err := rows.Scan(
			&category.ID,
			&category.Name,
			&category.Slug,
			&category.Is_active,
			&category.CreatedAt,
			&category.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, category)
	}

	return out, rows.Err()
}

func (s *Store) UpdateMenuCategory(ctx context.Context, category *MenuCategory) error {
	const q = `
UPDATE menu_categories
SET
	name = $1,
	slug = $2,
	is_active = $3,
	updated_at = NOW()
WHERE id = $4
RETURNING updated_at
`
	err := s.db.QueryRow(
		ctx,
		q,
		category.Name,
		category.Slug,
		category.Is_active,
		category.ID,
	).Scan(&category.UpdatedAt)

	return mapDBError(err)
}

func (s *Store) DeleteMenuCategory(ctx context.Context, id int64) error {
	const q = `DELETE FROM menu_categories WHERE id = $1`

	res, err := s.db.Exec(ctx, q, id)
	if err != nil {
		return err
	}

	return rowsAffectedOrNotFound(res)
}

func fromText(v pgtype.Text) *string {
	if v.Status != pgtype.Present {
		return nil
	}
	s := v.String
	return &s
}

func fromInt8(v pgtype.Int8) *int64 {
	if v.Status != pgtype.Present {
		return nil
	}
	n := v.Int
	return &n
}

func fromTimestamptz(v pgtype.Timestamptz) *time.Time {
	if v.Status != pgtype.Present {
		return nil
	}
	t := v.Time
	return &t
}

func (s *Store) CreateMenuItemWithIngredients(ctx context.Context, item *MenuItem, ingredients []*MenuItemIngredient) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	const qItem = `
		INSERT INTO menu_items (name, category_id, item_type, recipe_text, unit, current_price, product_url, description, is_active, created_by, status, approved_by, approved_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		RETURNING id, created_at, updated_at
	`
	err = tx.QueryRow(
		ctx, qItem,
		item.Name, item.CategoryID, item.ItemType, toNullString(item.RecipeText),
		item.Unit, item.CurrentPrice, toNullString(item.ProductURL), toNullString(item.Description),
		item.IsActive, item.CreatedBy, item.Status, toNullInt64(item.ApprovedBy), toNullTime(item.ApprovedAt),
	).Scan(&item.ID, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		return mapDBError(err)
	}

	if len(ingredients) > 0 {
		const qIngr = `
			INSERT INTO menu_item_ingredients (menu_item_id, ingredient_id, quantity)
			VALUES ($1, $2, $3)
			RETURNING id, created_at, updated_at
		`
		for _, ingr := range ingredients {
			ingr.MenuItemID = item.ID
			err = tx.QueryRow(ctx, qIngr, ingr.MenuItemID, ingr.IngredientID, ingr.Quantity).Scan(&ingr.ID, &ingr.CreatedAt, &ingr.UpdatedAt)
			if err != nil {
				return mapDBError(err)
			}
		}
	}

	return tx.Commit(ctx)
}

func (s *Store) UpdateMenuItemWithIngredients(ctx context.Context, item *MenuItem, ingredients []*MenuItemIngredient) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	const updateMenuItemQuery = `
		UPDATE menu_items
		SET name = $1, category_id = $2, item_type = $3, recipe_text = $4, unit = $5, current_price = $6,
		    product_url = $7, description = $8, is_active = $9, status = $10,
		    approved_by = $11, approved_at = $12, updated_at = NOW()
		WHERE id = $13
		RETURNING updated_at
	`
	err = tx.QueryRow(
		ctx, updateMenuItemQuery,
		item.Name, item.CategoryID, item.ItemType, toNullString(item.RecipeText),
		item.Unit, item.CurrentPrice, toNullString(item.ProductURL), toNullString(item.Description),
		item.IsActive, item.Status, toNullInt64(item.ApprovedBy), toNullTime(item.ApprovedAt),
		item.ID,
	).Scan(&item.UpdatedAt)
	if err != nil {
		return mapDBError(err)
	}

	const deleteIngredientsQuery = `DELETE FROM menu_item_ingredients WHERE menu_item_id = $1`
	if _, err = tx.Exec(ctx, deleteIngredientsQuery, item.ID); err != nil {
		return err
	}

	if len(ingredients) > 0 {
		const insertIngredientQuery = `
			INSERT INTO menu_item_ingredients (menu_item_id, ingredient_id, quantity)
			VALUES ($1, $2, $3)
			RETURNING id, created_at, updated_at
		`
		for _, ingr := range ingredients {
			ingr.MenuItemID = item.ID
			err = tx.QueryRow(ctx, insertIngredientQuery, ingr.MenuItemID, ingr.IngredientID, ingr.Quantity).Scan(&ingr.ID, &ingr.CreatedAt, &ingr.UpdatedAt)
			if err != nil {
				return mapDBError(err)
			}
		}
	}

	return tx.Commit(ctx)
}
