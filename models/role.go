package models

import "time"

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
