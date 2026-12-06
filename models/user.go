package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	IsActive        *bool      `json:"is_active" db:",default"`
	CreatedBy       *int64     `json:"created_by"`
	UpdatedBy       *int64     `json:"updated_by"`
	DeletedBy       *int64     `json:"deleted_by"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	DeletedAt       *time.Time `json:"deleted_at"`

	Roles []Role `json:"roles,omitzero" model:"belongs_to_many"`
}

func (u User) Active() bool {
	return u.IsActive == nil || *u.IsActive
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
