package authsession

import (
	"context"
	"database/sql"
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
			GetLoggerWithField("domain", "authsession"),
	}
}

func (db *DB) Create(ctx context.Context, session *Session) error {
	const q = `
		INSERT INTO auth_sessions (user_id, token_hash, expires_at)
		VALUES ($1, $2, $3)
		RETURNING id, created_at, updated_at
	`

	err := db.client.QueryRow(ctx, q, session.UserID, session.TokenHash, session.ExpiresAt).Scan(
		&session.ID,
		&session.CreatedAt,
		&session.UpdatedAt,
	)
	if err != nil {
		db.log.WithError(err).WithField("user_id", session.UserID).Error("create session failed")
		return err
	}

	return nil
}

func (db *DB) GetActiveByTokenHash(ctx context.Context, tokenHash string) (*Session, error) {
	const q = `
		SELECT id, user_id, token_hash, expires_at, revoked_at, created_at, updated_at
		FROM auth_sessions
		WHERE token_hash = $1
		  AND revoked_at IS NULL
		  AND expires_at > NOW()
		LIMIT 1
	`

	item := &Session{}
	var revokedAt sql.NullTime

	err := db.client.QueryRow(ctx, q, tokenHash).Scan(
		&item.ID,
		&item.UserID,
		&item.TokenHash,
		&item.ExpiresAt,
		&revokedAt,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, common.ErrNotFound
		}
		db.log.WithError(err).Error("get active session failed")
		return nil, err
	}

	if revokedAt.Valid {
		item.RevokedAt = &revokedAt.Time
	}

	return item, nil
}

func (db *DB) DeleteByTokenHash(ctx context.Context, tokenHash string) error {
	const q = `
		UPDATE auth_sessions
		SET revoked_at = NOW(), updated_at = NOW()
		WHERE token_hash = $1
		  AND revoked_at IS NULL
	`

	if _, err := db.client.Exec(ctx, q, tokenHash); err != nil {
		db.log.WithError(err).Error("delete session failed")
		return err
	}

	return nil
}

func (db *DB) DeleteExpired(ctx context.Context) error {
	const q = `
		DELETE FROM auth_sessions
		WHERE expires_at < NOW()
		   OR revoked_at IS NOT NULL
	`

	if _, err := db.client.Exec(ctx, q); err != nil {
		db.log.WithError(err).Error("delete expired sessions failed")
		return err
	}

	return nil
}
