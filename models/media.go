package models

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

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

// MediaKinds are the kinds of file the library filters by.
var MediaKinds = []string{"image", "document", "video", "audio"}

// documentTypes are the files the library counts as documents.
var documentTypes = []string{
	"application/pdf", "text/plain", "text/csv", "application/msword",
	"application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	"application/vnd.ms-excel", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	"application/vnd.ms-powerpoint", "application/vnd.openxmlformats-officedocument.presentationml.presentation",
	"application/vnd.oasis.opendocument.text", "application/vnd.oasis.opendocument.spreadsheet",
	"application/vnd.oasis.opendocument.presentation",
}

// MediaMatching keeps files whose name contains search, of the given kind;
// blank values keep everything.
func MediaMatching(search, kind string) func(*model.Builder[Media]) *model.Builder[Media] {
	return func(q *model.Builder[Media]) *model.Builder[Media] {
		if search != "" {
			q = q.WhereLike("name", "%"+search+"%", false)
		}
		switch kind {
		case "image", "video", "audio":
			q = q.WhereLike("mime_type", kind+"/%", true)
		case "document":
			q = q.WhereIn("mime_type", documentTypes)
		}

		return q
	}
}
