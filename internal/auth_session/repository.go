package authsession

import "context"

type Repository interface {
	Create(ctx context.Context, session *Session) error
	GetActiveByTokenHash(ctx context.Context, tokenHash string) (*Session, error)
	DeleteByTokenHash(ctx context.Context, tokenHash string) error
	DeleteExpired(ctx context.Context) error
}
