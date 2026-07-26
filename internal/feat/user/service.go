package user

import (
	"context"

	"awe-api/pkg/password"
)

type Service struct {
	repo   *Repository
	hasher *password.Hasher
}

// NewService returns a new user service.
func NewService(repo *Repository, hasher *password.Hasher) *Service {
	return &Service{
		repo:   repo,
		hasher: hasher,
	}
}

// Create creates a new user with a hashed password.
func (s *Service) Create(ctx context.Context, req CreateUserRequestImpl) (*User, error) {
	hash, err := s.hasher.Hash(req.Password)
	if err != nil {
		return nil, err
	}

	user := &User{
		Nickname:     req.Nickname,
		Email:        req.Email,
		PasswordHash: hash,
	}
	return user, s.repo.Create(ctx, user)
}

// Authenticate verifies credentials and returns the user.
func (s *Service) Authenticate(ctx context.Context, req AuthenticateRequestImpl) (*User, error) {
	user, err := s.repo.FindByEmail(ctx, req.Email)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	if err := s.hasher.Compare(user.PasswordHash, req.Password); err != nil {
		return nil, ErrInvalidCredentials
	}

	return user, nil
}
