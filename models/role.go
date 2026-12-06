package models

import (
	"context"
	"time"

	"go.laravel.com/db"
)

const (
	SuperAdminRole = "super-admin"
	DefaultRole    = "user"
)

type Role struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Label     string    `json:"label"`
	CreatedBy *int64    `json:"created_by"`
	UpdatedBy *int64    `json:"updated_by"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Users            []User       `json:"users,omitzero" model:"belongs_to_many"`
	UsersCount       *int         `json:"users_count,omitzero" model:"count"`
	Permissions      []Permission `json:"permissions,omitzero" model:"belongs_to_many"`
	PermissionsCount *int         `json:"permissions_count,omitzero" model:"count"`
}

func (r *Role) Creating(ctx context.Context) error {
	blameCreate(ctx, &r.CreatedBy, &r.UpdatedBy)

	return nil
}

func (r *Role) Updating(ctx context.Context, values db.Values) error {
	blameUpdate(ctx, values)

	return nil
}
