package authotp

import "context"

type Repository interface {
	UpsertActive(ctx context.Context, otp *OTP) error
	GetActive(ctx context.Context, email string, purpose Purpose) (*OTP, error)
	Consume(ctx context.Context, id int64) error
	DecrementAttempts(ctx context.Context, id int64) error
	IncrementResend(ctx context.Context, id int64) error
	DeleteExpired(ctx context.Context) error
}
