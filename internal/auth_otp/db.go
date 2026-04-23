package authotp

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
			GetLoggerWithField("domain", "authotp"),
	}
}

func (db *DB) UpsertActive(ctx context.Context, otp *OTP) error {
	query := `
		INSERT INTO auth_otps (
			email, purpose, code_hash, attempts_left, resend_count, expires_at
		)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT ((LOWER(email)), purpose) WHERE consumed_at IS NULL
		DO UPDATE SET
			code_hash = EXCLUDED.code_hash,
			attempts_left = EXCLUDED.attempts_left,
			resend_count = EXCLUDED.resend_count,
			expires_at = EXCLUDED.expires_at,
			updated_at = NOW(),
			consumed_at = NULL
		RETURNING id, created_at, updated_at
	`

	err := db.client.QueryRow(
		ctx,
		query,
		otp.Email,
		string(otp.Purpose),
		otp.CodeHash,
		otp.AttemptsLeft,
		otp.ResendCount,
		otp.ExpiresAt,
	).Scan(&otp.ID, &otp.CreatedAt, &otp.UpdatedAt)
	if err != nil {
		db.log.WithError(err).Error("upsert active otp failed")
		return err
	}

	return nil
}

func (db *DB) GetActive(ctx context.Context, email string, purpose Purpose) (*OTP, error) {
	query := `
		SELECT id, email, purpose, code_hash, attempts_left, resend_count,
		       expires_at, created_at, updated_at
		FROM auth_otps
		WHERE LOWER(email) = LOWER($1)
		  AND purpose = $2
		  AND consumed_at IS NULL
		ORDER BY id DESC
		LIMIT 1
	`

	var item OTP

	err := db.client.QueryRow(ctx, query, email, string(purpose)).Scan(
		&item.ID,
		&item.Email,
		&item.Purpose,
		&item.CodeHash,
		&item.AttemptsLeft,
		&item.ResendCount,
		&item.ExpiresAt,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, common.ErrNotFound
		}
		db.log.WithError(err).WithField("email", email).Error("get active otp failed")
		return nil, err
	}

	return &item, nil
}

func (db *DB) Consume(ctx context.Context, id int64) error {
	query := `
		UPDATE auth_otps
		SET consumed_at = NOW(), updated_at = NOW()
		WHERE id = $1
	`
	_, err := db.client.Exec(ctx, query, id)
	if err != nil {
		db.log.WithError(err).WithField("otp_id", id).Error("consume otp failed")
		return err
	}
	return nil
}

func (db *DB) DecrementAttempts(ctx context.Context, id int64) error {
	query := `
		UPDATE auth_otps
		SET attempts_left = attempts_left - 1,
		    updated_at = NOW()
		WHERE id = $1
		  AND attempts_left > 0
	`
	_, err := db.client.Exec(ctx, query, id)
	if err != nil {
		db.log.WithError(err).WithField("otp_id", id).Error("decrement otp attempts failed")
		return err
	}
	return nil
}

func (db *DB) IncrementResend(ctx context.Context, id int64) error {
	query := `
		UPDATE auth_otps
		SET resend_count = resend_count + 1,
		    updated_at = NOW()
		WHERE id = $1
	`
	_, err := db.client.Exec(ctx, query, id)
	if err != nil {
		db.log.WithError(err).WithField("otp_id", id).Error("increment resend count failed")
		return err
	}
	return nil
}

func (db *DB) DeleteExpired(ctx context.Context) error {
	query := `
		DELETE FROM auth_otps
		WHERE expires_at < NOW()
		   OR consumed_at IS NOT NULL
	`
	_, err := db.client.Exec(ctx, query)
	if err != nil {
		db.log.WithError(err).Error("delete expired otps failed")
		return err
	}
	return nil
}
