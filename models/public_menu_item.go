package models

import (
	"context"
	"time"

	"go.laravel.com/db"

	"app/i18n"
)

// PublicMenuItem is a link in the public site's navigation: a page of the
// site, by its path, or another site's address. Items nest one level, under
// a top-level item.
type PublicMenuItem struct {
	ID                int64                      `json:"id"`
	ParentID          *int64                     `json:"parent_id"`
	Label             string                     `json:"label"`
	LabelTranslations db.JSON[i18n.Translations] `json:"label_translations" db:",default"`
	URL               string                     `json:"url"`
	SortOrder         int                        `json:"sort_order"`
	IsActive          bool                       `json:"is_active"`
	CreatedBy         *int64                     `json:"created_by"`
	UpdatedBy         *int64                     `json:"updated_by"`
	CreatedAt         time.Time                  `json:"created_at"`
	UpdatedAt         time.Time                  `json:"updated_at"`
}

func (m *PublicMenuItem) Creating(ctx context.Context) error {
	blameCreate(ctx, &m.CreatedBy, &m.UpdatedBy)

	return nil
}

func (m *PublicMenuItem) Updating(ctx context.Context, values db.Values) error {
	blameUpdate(ctx, values)

	return nil
}

// External reports whether the item leads off the site.
func (m *PublicMenuItem) External() bool {
	return len(m.URL) > 0 && m.URL[0] != '/'
}
