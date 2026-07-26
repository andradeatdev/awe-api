package user

import "github.com/uptrace/bun"

type User struct {
	bun.BaseModel `bun:"table:users,alias:u"`

	ID           int    `bun:"id,pk,autoincrement"`
	Nickname     string `bun:",unique,notnull"`
	PasswordHash string `bun:",notnull" json:"-"`
	Email        string `bun:",unique,notnull"`
}

type CreateUserRequestImpl struct {
	Nickname string `json:"nickname" validate:"required,min=3,max=30"`
	Password string `json:"password" validate:"required,min=8"`
	Email    string `json:"email" validate:"required,email"`
}

type AuthenticateRequestImpl struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type UserResponse struct {
	ID       int    `json:"id"`
	Nickname string `json:"nickname"`
	Email    string `json:"email"`
}
