package authotp

import "time"

type Purpose string

const (
	PurposeRegistration Purpose = "registration"
	PurposeLogin        Purpose = "login"
)

type OTP struct {
	ID           int64
	Email        string
	Purpose      Purpose
	CodeHash     string
	AttemptsLeft int
	ResendCount  int
	ExpiresAt    time.Time
	ConsumedAt   *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
