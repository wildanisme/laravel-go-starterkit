package models

import (
	"context"
	"time"

	"go.laravel.com/db"
)

type Translation struct {
	ID        int64     `json:"id"`
	Locale    string    `json:"locale"`
	GroupName string    `json:"group_name"`
	Source    string    `json:"source"`
	Value     string    `json:"value"`
	CreatedBy *int64    `json:"created_by"`
	UpdatedBy *int64    `json:"updated_by"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (t *Translation) Creating(ctx context.Context) error {
	blameCreate(ctx, &t.CreatedBy, &t.UpdatedBy)

	return nil
}

func (t *Translation) Updating(ctx context.Context, values db.Values) error {
	blameUpdate(ctx, values)

	return nil
}
