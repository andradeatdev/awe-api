package user

import (
	"context"
	"strings"

	"github.com/uptrace/bun"
)

type Repository struct {
	db *bun.DB
}

// NewRepository returns a new user repository.
func NewRepository(db *bun.DB) *Repository {
	return &Repository{
		db: db,
	}
}

// Create creates a new user in the database.
func (r *Repository) Create(ctx context.Context, user *User) error {
	_, err := r.db.NewInsert().
		Model(user).
		Exec(ctx)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			if strings.Contains(err.Error(), ".email") {
				return ErrEmailAlreadyExists
			}
			if strings.Contains(err.Error(), ".nickname") {
				return ErrNicknameAlreadyExists
			}
		}
		return err
	}
	return nil
}

// FindByEmail finds a user by email.
func (r *Repository) FindByEmail(ctx context.Context, email string) (*User, error) {
	var user User
	err := r.db.NewSelect().
		Model(&user).
		Where("email = ?", email).
		Scan(ctx)
	if err != nil {
		return nil, ErrUserNotFound
	}
	return &user, nil
}
