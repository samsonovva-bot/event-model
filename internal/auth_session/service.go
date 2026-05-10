package authsession

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"myapp/pkg/logger"
)

const tokenBytes = 32

type Service struct {
	repo Repository
	log  *logger.Logger
}

func NewService(repo Repository, log *logger.Logger) *Service {
	return &Service{
		repo: repo,
		log: log.
			GetLoggerWithField("layer", "service").
			GetLoggerWithField("domain", "authsession"),
	}
}

func (s *Service) Create(ctx context.Context, userID int64, ttl time.Duration) (string, error) {
	if userID <= 0 {
		return "", errors.New("invalid user id")
	}
	if ttl <= 0 {
		return "", errors.New("invalid session ttl")
	}

	token, err := generateToken()
	if err != nil {
		return "", err
	}

	item := &Session{
		UserID:    userID,
		TokenHash: hashToken(token),
		ExpiresAt: time.Now().Add(ttl),
	}
	if err := s.repo.Create(ctx, item); err != nil {
		return "", err
	}

	return token, nil
}

func (s *Service) GetActive(ctx context.Context, token string) (*Session, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, errors.New("session token is required")
	}

	return s.repo.GetActiveByTokenHash(ctx, hashToken(token))
}

func (s *Service) Delete(ctx context.Context, token string) error {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil
	}

	return s.repo.DeleteByTokenHash(ctx, hashToken(token))
}

func (s *Service) Cleanup(ctx context.Context) error {
	return s.repo.DeleteExpired(ctx)
}

func generateToken() (string, error) {
	raw := make([]byte, tokenBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(raw), nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
