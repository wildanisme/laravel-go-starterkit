package models

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// Language is one language the application may be shown in. Exactly one is
// the default: the language for visitors who haven't chosen, and the one
// any missing translation falls back to.
type Language struct {
	ID        int64     `json:"id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	IsDefault bool      `json:"is_default"`
	IsActive  bool      `json:"is_active"`
	SortOrder int       `json:"sort_order"`
	CreatedBy *int64    `json:"created_by"`
	UpdatedBy *int64    `json:"updated_by"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (l *Language) Creating(ctx context.Context) error {
	blameCreate(ctx, &l.CreatedBy, &l.UpdatedBy)

	return nil
}

func (l *Language) Updating(ctx context.Context, values db.Values) error {
	blameUpdate(ctx, values)

	return nil
}

// FallbackLocale is used when no language is stored yet, such as before
// the languages seeder has run.
const FallbackLocale = "en"

// ActiveLanguages lists the languages people may choose, default first.
func ActiveLanguages(ctx context.Context) ([]Language, error) {
	return model.Query[Language]().
		WhereEq("is_active", true).
		OrderByDesc("is_default").
		OrderBy("sort_order").
		OrderBy("code").
		Get(ctx)
}
