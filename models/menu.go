package models

import (
	"context"
	"time"

	"go.laravel.com/db"
)

type Menu struct {
	ID        int64      `json:"id"`
	ParentID  *int64     `json:"parent_id"`
	Key       string     `json:"key"`
	Title     string     `json:"title"`
	Icon      *string    `json:"icon"`
	Path      *string    `json:"path"`
	SortOrder int64      `json:"sort_order"`
	IsActive  *bool      `json:"is_active" db:",default"`
	CreatedBy *int64     `json:"created_by"`
	UpdatedBy *int64     `json:"updated_by"`
	DeletedBy *int64     `json:"deleted_by"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at"`

	Parent      *Menu        `json:"parent,omitzero" model:"belongs_to"`
	Children    []Menu       `json:"children,omitzero" model:"has_many,foreign_key=parent_id"`
	Permissions []Permission `json:"permissions,omitzero" model:"has_many"`
}

func (m Menu) Active() bool {
	return m.IsActive == nil || *m.IsActive
}

func (m *Menu) Creating(ctx context.Context) error {
	blameCreate(ctx, &m.CreatedBy, &m.UpdatedBy)

	return nil
}

func (m *Menu) Updating(ctx context.Context, values db.Values) error {
	blameUpdate(ctx, values)

	return nil
}
