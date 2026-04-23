package authotp

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"myapp/internal/events/common"
	"myapp/pkg/logger"
)

var (
	ErrInvalidCode        = errors.New("invalid otp code")
	ErrAttemptsExceeded   = errors.New("otp attempts exceeded")
	ErrResendLimitReached = errors.New("otp resend limit reached")
)

const defaultAttempts = 5

type Service struct {
	repo Repository
	log  *logger.Logger
}

func NewService(repo Repository, log *logger.Logger) *Service {
	return &Service{
		repo: repo,
		log: log.
			GetLoggerWithField("layer", "service").
			GetLoggerWithField("domain", "authotp"),
	}
}

func (s *Service) SaveCode(ctx context.Context, email string, purpose Purpose, code string, ttl time.Duration) (*OTP, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" {
		return nil, errors.New("email is required")
	}
	if code == "" {
		return nil, errors.New("code is required")
	}

	item := &OTP{
		Email:        email,
		Purpose:      purpose,
		CodeHash:     hashCode(code),
		AttemptsLeft: defaultAttempts,
		ResendCount:  0,
		ExpiresAt:    time.Now().Add(ttl),
	}

	if err := s.repo.UpsertActive(ctx, item); err != nil {
		return nil, err
	}

	return item, nil
}

func (s *Service) GetActive(ctx context.Context, email string, purpose Purpose) (*OTP, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" {
		return nil, errors.New("email is required")
	}
	return s.repo.GetActive(ctx, email, purpose)
}

func (s *Service) VerifyCode(ctx context.Context, email string, purpose Purpose, code string) (*OTP, error) {
	item, err := s.repo.GetActive(ctx, email, purpose)
	if err != nil {
		return nil, err
	}

	if time.Now().After(item.ExpiresAt) {
		return nil, common.ErrNotFound
	}

	if item.AttemptsLeft <= 0 {
		return nil, ErrAttemptsExceeded
	}

	if item.CodeHash != hashCode(code) {
		_ = s.repo.DecrementAttempts(ctx, item.ID)
		return nil, ErrInvalidCode
	}

	if err := s.repo.Consume(ctx, item.ID); err != nil {
		return nil, err
	}

	return item, nil
}

func (s *Service) ResendCode(ctx context.Context, email string, purpose Purpose, code string, ttl time.Duration, maxResends int) (*OTP, error) {
	item, err := s.repo.GetActive(ctx, email, purpose)
	if err != nil {
		return nil, err
	}

	if time.Now().After(item.ExpiresAt) {
		return nil, common.ErrNotFound
	}

	if item.ResendCount >= maxResends {
		return nil, ErrResendLimitReached
	}

	item.CodeHash = hashCode(code)
	item.AttemptsLeft = defaultAttempts
	item.ResendCount++
	item.ExpiresAt = time.Now().Add(ttl)
	item.ConsumedAt = nil

	if err := s.repo.UpsertActive(ctx, item); err != nil {
		return nil, err
	}

	return item, nil
}

func (s *Service) Cleanup(ctx context.Context) error {
	return s.repo.DeleteExpired(ctx)
}

func hashCode(code string) string {
	sum := sha256.Sum256([]byte(code))
	return hex.EncodeToString(sum[:])
}
