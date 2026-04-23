package users

import (
	"context"
	"errors"

	"myapp/internal/events/common"
	"myapp/pkg/logger"

	"github.com/jackc/pgx/v4"
	"github.com/jackc/pgx/v4/pgxpool"
)

type DB struct {
	client *pgxpool.Pool
	log    *logger.Logger
}

func NewDB(client *pgxpool.Pool, log *logger.Logger) *DB {
	return &DB{
		client: client,
		log: log.
			GetLoggerWithField("layer", "repository").
			GetLoggerWithField("domain", "users"),
	}
}

func (db *DB) Create(ctx context.Context, user *User) error {
	query := `
		INSERT INTO users (name, age, email, password_hash, quantity_event, experience, role)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at, updated_at
	`

	db.log.WithField("email", user.Email).Info("create user")

	err := db.client.QueryRow(
		ctx,
		query,
		user.Name,
		user.Age,
		user.Email,
		user.PasswordHash,
		user.QuantityEvent,
		user.Experience,
		user.Role,
	).Scan(
		&user.ID,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		db.log.WithError(err).WithField("email", user.Email).Error("create user failed")
		return err
	}

	return nil
}

func (db *DB) GetByID(ctx context.Context, id int64) (*User, error) {
	query := `
		SELECT id, name, age, email, password_hash, quantity_event, experience, role, created_at, updated_at
		FROM users
		WHERE id = $1
	`

	var user User

	err := db.client.QueryRow(ctx, query, id).Scan(
		&user.ID,
		&user.Name,
		&user.Age,
		&user.Email,
		&user.PasswordHash,
		&user.QuantityEvent,
		&user.Experience,
		&user.Role,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		db.log.WithError(err).WithField("user_id", id).Error("get user by id failed")
		return nil, err
	}

	return &user, nil
}

func (db *DB) GetByEmail(ctx context.Context, email string) (*User, error) {
	query := `
		SELECT id, name, age, email, password_hash, quantity_event, experience, role, created_at, updated_at
		FROM users
		WHERE email = $1
	`

	var user User

	err := db.client.QueryRow(ctx, query, email).Scan(
		&user.ID,
		&user.Name,
		&user.Age,
		&user.Email,
		&user.PasswordHash,
		&user.QuantityEvent,
		&user.Experience,
		&user.Role,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, common.ErrNotFound
		}

		db.log.WithError(err).WithField("email", email).Error("get user by email failed")
		return nil, err
	}

	return &user, nil
}

func (db *DB) List(ctx context.Context) ([]User, error) {
	query := `
		SELECT id, name, age, email, password_hash, quantity_event, experience, role, created_at, updated_at
		FROM users
		ORDER BY id ASC
	`

	rows, err := db.client.Query(ctx, query)
	if err != nil {
		db.log.WithError(err).Error("list users query failed")
		return nil, err
	}
	defer rows.Close()

	users := make([]User, 0)

	for rows.Next() {
		var user User

		err = rows.Scan(
			&user.ID,
			&user.Name,
			&user.Age,
			&user.Email,
			&user.PasswordHash,
			&user.QuantityEvent,
			&user.Experience,
			&user.Role,
			&user.CreatedAt,
			&user.UpdatedAt,
		)
		if err != nil {
			db.log.WithError(err).Error("scan user failed")
			return nil, err
		}

		users = append(users, user)
	}

	if err = rows.Err(); err != nil {
		db.log.WithError(err).Error("list users rows error")
		return nil, err
	}

	return users, nil
}

func (db *DB) Update(ctx context.Context, user *User) error {
	query := `
		UPDATE users
		SET name = $1,
			age = $2,
			email = $3,
			password_hash = $4,
			quantity_event = $5,
			experience = $6,
			role = $7,
			updated_at = NOW()
		WHERE id = $8
		RETURNING updated_at
	`

	err := db.client.QueryRow(
		ctx,
		query,
		user.Name,
		user.Age,
		user.Email,
		user.PasswordHash,
		user.QuantityEvent,
		user.Experience,
		user.Role,
		user.ID,
	).Scan(&user.UpdatedAt)
	if err != nil {
		db.log.WithError(err).WithField("user_id", user.ID).Error("update user failed")
		return err
	}

	return nil
}

func (db *DB) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM users WHERE id = $1`

	_, err := db.client.Exec(ctx, query, id)
	if err != nil {
		db.log.WithError(err).WithField("user_id", id).Error("delete user failed")
		return err
	}

	return nil
}
