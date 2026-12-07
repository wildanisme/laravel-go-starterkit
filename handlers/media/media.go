// Package media manages the media library: the files uploaded for use
// across the site.
package media

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/i18n"
	"app/models"
	"app/services"
)

type Filters struct {
	Search string `json:"search"`
	Type   string `json:"type"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Search, rule.Max(100)),
		rule.Field(&f.Type, rule.In("image", "document", "video", "audio")),
	)
}

// documents are the types the Documents filter shows.
var documents = []string{
	"application/pdf", "text/plain", "text/csv", "application/msword",
	"application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	"application/vnd.ms-excel", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	"application/vnd.ms-powerpoint", "application/vnd.openxmlformats-officedocument.presentationml.presentation",
	"application/vnd.oasis.opendocument.text", "application/vnd.oasis.opendocument.spreadsheet",
	"application/vnd.oasis.opendocument.presentation",
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	page, err := model.Query[models.Media]().
		With("creator").
		When(filters.Search != "", func(q *model.Builder[models.Media]) *model.Builder[models.Media] {
			return q.WhereLike("name", "%"+filters.Search+"%", false)
		}).
		When(filters.Type == "image", func(q *model.Builder[models.Media]) *model.Builder[models.Media] {
			return q.WhereLike("mime_type", "image/%", true)
		}).
		When(filters.Type == "video", func(q *model.Builder[models.Media]) *model.Builder[models.Media] {
			return q.WhereLike("mime_type", "video/%", true)
		}).
		When(filters.Type == "audio", func(q *model.Builder[models.Media]) *model.Builder[models.Media] {
			return q.WhereLike("mime_type", "audio/%", true)
		}).
		When(filters.Type == "document", func(q *model.Builder[models.Media]) *model.Builder[models.Media] {
			return q.WhereIn("mime_type", documents)
		}).
		OrderByDesc("id").
		Paginate(r, r.Page(24))
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.MediaURLs(r, page.Items()); err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: i18n.T(r, "Media")})

	return inertia.Render("media/Index", inertia.Props{
		"media":   page.WithQueryString().OnEachSide(1),
		"filters": filters,
		"accept":  actions.MediaTypes,
		"maxKB":   actions.MaxMediaKB,
	})
}

type AltForm struct {
	Alt             string             `json:"alt"`
	AltTranslations map[string]*string `json:"alt_translations"`
}

func (f *AltForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Alt, rule.Max(300)).Label("alternative text"),
		rule.Field(&f.AltTranslations, rule.Max(20), rule.Each(rule.Max(300)).Label("alternative text")).Label("alternative text"),
	)
}

// Update describes an image for people who can't see it.
func Update(r *web.Request) *web.Response {
	media, err := model.FromRoute[models.Media](r, "media")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[AltForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &media, db.Values{
		"alt":              form.Alt,
		"alt_translations": db.JSON[i18n.Translations]{V: i18n.Collect(form.AltTranslations, services.From(r).Translator.Codes())},
	}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", i18n.T(r, "Description saved."))

	return web.Back()
}

// Destroy removes the file from its disk and the library.
func Destroy(r *web.Request) *web.Response {
	media, err := model.FromRoute[models.Media](r, "media")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &media); err != nil {
		return web.Fail(err)
	}
	if err := actions.DeleteFile(r, media.Disk, media.Path); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", i18n.T(r, "File deleted."))

	return web.Back()
}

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
