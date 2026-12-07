// Package media manages the media library: the files uploaded for use
// across the site.
package media

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/i18n"
	"app/models"
)

type UploadForm struct {
	Files []*web.Upload `json:"files"`
}

func (f *UploadForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Files, rule.Required, rule.Max(20),
			rule.Each(rule.File, rule.Mimes(actions.MediaTypes...), rule.Max(actions.MaxMediaKB)).Label("file")).Label("files"),
	)
}

// Store adds every uploaded file to the library, or none of them.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[UploadForm]()
	if err != nil {
		return web.Fail(err)
	}

	var stored []models.Media
	err = db.Transaction(r, func(ctx context.Context) error {
		for _, upload := range form.Files {
			media, err := actions.StoreMedia(ctx, upload)
			if err != nil {
				return err
			}
			stored = append(stored, media)
		}

		return nil
	})
	if err != nil {
		// The records rolled back; their files go too.
		for _, media := range stored {
			_ = actions.DeleteFile(r, media.Disk, media.Path)
		}

		return web.Fail(err)
	}

	inertia.Flash(r, "toast", i18n.T(r, "Uploaded :count files.", i18n.Args{"count": len(form.Files)}))

	return web.Back()
}
