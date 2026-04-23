package users

import (
	"context"
	"errors"
	"net/mail"
	"strings"

	"myapp/pkg/logger"
)

type Service struct {
	repo Repository
	log  *logger.Logger
}

func NewService(repo Repository, log *logger.Logger) *Service {
	return &Service{
		repo: repo,
		log: log.
			GetLoggerWithField("layer", "service").
			GetLoggerWithField("domain", "users"),
	}
}

func (s *Service) Create(ctx context.Context, user *User) error {
	if err := validateUser(user, false); err != nil {
		return err
	}

	s.log.WithField("email", user.Email).Info("service create user")
	return s.repo.Create(ctx, user)
}

func (s *Service) GetByID(ctx context.Context, id int64) (*User, error) {
	if id <= 0 {
		return nil, errors.New("invalid user id")
	}

	return s.repo.GetByID(ctx, id)
}

func (s *Service) GetByEmail(ctx context.Context, email string) (*User, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" {
		return nil, errors.New("email is required")
	}

	if _, err := mail.ParseAddress(email); err != nil {
		return nil, errors.New("invalid email format")
	}

	return s.repo.GetByEmail(ctx, email)
}

func (s *Service) List(ctx context.Context) ([]User, error) {
	return s.repo.List(ctx)
}

func (s *Service) Update(ctx context.Context, user *User) error {
	if err := validateUser(user, true); err != nil {
		return err
	}

	s.log.WithField("user_id", user.ID).Info("service update user")
	return s.repo.Update(ctx, user)
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return errors.New("invalid user id")
	}

	s.log.WithField("user_id", id).Info("service delete user")
	return s.repo.Delete(ctx, id)
}

func validateUser(user *User, checkID bool) error {
	if user == nil {
		return errors.New("user is nil")
	}

	if checkID && user.ID <= 0 {
		return errors.New("invalid user id")
	}

	user.Name = strings.TrimSpace(user.Name)
	if user.Name == "" {
		return errors.New("user name is required")
	}

	if user.Age <= 0 {
		return errors.New("user age must be greater than 0")
	}

	user.Email = strings.TrimSpace(strings.ToLower(user.Email))
	if user.Email == "" {
		return errors.New("user email is required")
	}

	if _, err := mail.ParseAddress(user.Email); err != nil {
		return errors.New("invalid email format")
	}

	user.PasswordHash = strings.TrimSpace(user.PasswordHash)
	if user.PasswordHash == "" {
		return errors.New("user password is required")
	}

	if user.QuantityEvent < 0 {
		return errors.New("user quantity event must be greater than or equal to 0")
	}

	if user.Experience < 0 {
		return errors.New("user experience must be greater than or equal to 0")
	}

	if user.Role == "" {
		user.Role = RoleUser
	}

	switch user.Role {
	case RoleAdmin, RoleModerator, RoleUser:
	default:
		return errors.New("invalid user role")
	}

	return nil
}
