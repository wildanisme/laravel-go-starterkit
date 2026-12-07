package models

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"go.laravel.com/db"

	"app/i18n"
)

// Media is an uploaded file in the media library, on the disk it was
// stored on: the server's public disk, or the bucket from the storage
// settings. Images record their size in pixels and alternative text, per
// language, for people who can't see them.
type Media struct {
	ID              int64                      `json:"id"`
	Disk            string                     `json:"disk"`
	Path            string                     `json:"path"`
	Name            string                     `json:"name"`
	MimeType        string                     `json:"mime_type"`
	Size            int64                      `json:"size"`
	Width           *int                       `json:"width"`
	Height          *int                       `json:"height"`
	Alt             string                     `json:"alt"`
	AltTranslations db.JSON[i18n.Translations] `json:"alt_translations" db:",default"`
	CreatedBy       *int64                     `json:"created_by"`
	UpdatedBy       *int64                     `json:"updated_by"`
	CreatedAt       time.Time                  `json:"created_at"`
	UpdatedAt       time.Time                  `json:"updated_at"`

	// URL is where the file is now, filled in by actions.MediaURLs; in a
	// private bucket it expires. Link is the lasting address to put in
	// content, which redirects to it.
	URL  string `json:"url" db:"-"`
	Link string `json:"link" db:"-"`
	// Creator is who uploaded the file, when loaded.
	Creator *User `json:"creator,omitzero" model:"belongs_to,foreign_key=created_by"`
}

func (Media) TableName() string { return "media" }

func (m *Media) Creating(ctx context.Context) error {
	blameCreate(ctx, &m.CreatedBy, &m.UpdatedBy)

	return nil
}

func (m *Media) Updating(ctx context.Context, values db.Values) error {
	blameUpdate(ctx, values)

	return nil
}

// LinkPath is the lasting address of the file, named after it for people
// reading the link.
func (m *Media) LinkPath() string {
	return fmt.Sprintf("/files/%d/%s", m.ID, url.PathEscape(m.Name))
}

// IsImage reports whether the file is a picture a page can show.
func (m *Media) IsImage() bool {
	return strings.HasPrefix(m.MimeType, "image/")
}
