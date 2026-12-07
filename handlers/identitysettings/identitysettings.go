// Package identitysettings edits the site's logos, favicon, and brand
// colour, picked from the media library.
package identitysettings

import (
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/i18n"
	"app/models"
	"app/settings"
)

// Favicons are the image types browsers take as a site's icon.
var favicons = []string{"image/png", "image/x-icon", "image/vnd.microsoft.icon"}

type IdentityForm struct {
	LogoID     *int64 `json:"logo_id"`
	LogoDarkID *int64 `json:"logo_dark_id"`
	FaviconID  *int64 `json:"favicon_id"`
	BrandColor string `json:"brand_color"`
}

func (f *IdentityForm) Rules() validation.Rules {
	image := func() validation.Rule {
		return model.Exists[models.Media]().
			WhereGroup(func(q *model.Builder[models.Media]) *model.Builder[models.Media] {
				return q.WhereLike("mime_type", "image/%", true).WhereNotIn("mime_type", []string{"image/x-icon", "image/vnd.microsoft.icon"})
			}).
			Message("Pick an image from the media library.")
	}
	favicon := model.Exists[models.Media]().
		WhereGroup(func(q *model.Builder[models.Media]) *model.Builder[models.Media] {
			return q.WhereIn("mime_type", favicons)
		}).
		Message("Pick a PNG or ICO file from the media library.")

	return validation.For(f,
		rule.Field(&f.LogoID, image()).Label("logo"),
		rule.Field(&f.LogoDarkID, image()).Label("dark logo"),
		rule.Field(&f.FaviconID, favicon).Label("favicon"),
		rule.Field(&f.BrandColor, rule.Regex(`^#[0-9a-fA-F]{6}$`).Message("Pick a colour like #1d4ed8.")).Label("brand colour"),
	)
}

// choice is a picked file as the picker shows it.
type choice struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	URL  string `json:"url"`
}

func Edit(r *web.Request) *web.Response {
	identity, err := actions.Settings[settings.Identity](r)
	if err != nil {
		return web.Fail(err)
	}

	props := inertia.Props{"brand_color": identity.BrandColor}
	for key, file := range map[string]settings.File{"logo": identity.Logo, "logo_dark": identity.LogoDark, "favicon": identity.Favicon} {
		props[key] = nil
		if file.Empty() {
			continue
		}
		url, err := actions.FileURL(r, file.Disk, file.Path)
		if err != nil {
			return web.Fail(err)
		}
		props[key] = choice{ID: file.MediaID, Name: file.Path, URL: url}
	}

	head.Merge(r, head.Head{Title: i18n.T(r, "Site settings")})

	return inertia.Render("site-settings/Identity", inertia.Props{"identity": props})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[IdentityForm]()
	if err != nil {
		return web.Fail(err)
	}
	current, err := actions.Settings[settings.Identity](r)
	if err != nil {
		return web.Fail(err)
	}

	next := settings.Identity{BrandColor: form.BrandColor}
	for _, slot := range []struct {
		file *settings.File
		id   *int64
	}{
		{&next.Logo, form.LogoID},
		{&next.LogoDark, form.LogoDarkID},
		{&next.Favicon, form.FaviconID},
	} {
		if slot.id == nil {
			continue
		}
		media, err := model.Find[models.Media](r, *slot.id)
		if err != nil {
			return web.Fail(err)
		}
		*slot.file = settings.File{MediaID: media.ID, Disk: media.Disk, Path: media.Path}
	}

	if err := actions.SaveSettings(r, next); err != nil {
		return web.Fail(err)
	}
	// Files uploaded here before the media library don't belong to it, so
	// nothing else would ever remove them.
	for _, old := range []settings.File{current.Logo, current.LogoDark, current.Favicon} {
		if old.MediaID == 0 && !old.Empty() && old != next.Logo && old != next.LogoDark && old != next.Favicon {
			_ = actions.DeleteFile(r, old.Disk, old.Path)
		}
	}

	inertia.Flash(r, "toast", i18n.T(r, "Settings saved."))

	return web.RedirectRoute("site-settings.identity.edit")
}
