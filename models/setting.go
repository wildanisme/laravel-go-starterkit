package models

import (
	"context"
	"encoding/json"
	"time"

	"go.laravel.com/db"
)

// Setting is one section of the site's settings.
type Setting struct {
	ID        int64                    `json:"id"`
	Section   string                   `json:"section"`
	Values    db.JSON[json.RawMessage] `json:"values" db:",default"`
	CreatedBy *int64                   `json:"created_by"`
	UpdatedBy *int64                   `json:"updated_by"`
	CreatedAt time.Time                `json:"created_at"`
	UpdatedAt time.Time                `json:"updated_at"`
}

func (s *Setting) Creating(ctx context.Context) error {
	blameCreate(ctx, &s.CreatedBy, &s.UpdatedBy)

	return nil
}

func (s *Setting) Updating(ctx context.Context, values db.Values) error {
	blameUpdate(ctx, values)

	return nil
}
