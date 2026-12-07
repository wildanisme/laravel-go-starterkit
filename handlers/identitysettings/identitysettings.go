// Package identitysettings edits the site's logos, favicon, and brand
// colour.
package identitysettings

import (
	"context"

	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/i18n"
	"app/settings"
)

// SVG is left out on purpose: served from the site's own address, an SVG
// file can run scripts.
var images = []string{"png", "jpg", "webp"}

type IdentityForm struct {
	Logo           *web.Upload `json:"logo"`
	LogoDark       *web.Upload `json:"logo_dark"`
	Favicon        *web.Upload `json:"favicon"`
	RemoveLogo     bool        `json:"remove_logo"`
	RemoveLogoDark bool        `json:"remove_logo_dark"`
	RemoveFavicon  bool        `json:"remove_favicon"`
	BrandColor     string      `json:"brand_color"`
}

func (f *IdentityForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Logo, rule.File, rule.Mimes(images...), rule.Max(2048)),
		rule.Field(&f.LogoDark, rule.File, rule.Mimes(images...), rule.Max(2048)).Label("dark logo"),
		rule.Field(&f.Favicon, rule.File, rule.Mimes("png", "ico"), rule.Max(512)),
		rule.Field(&f.BrandColor, rule.Regex(`^#[0-9a-fA-F]{6}$`).Message("Pick a colour like #1d4ed8.")).Label("brand colour"),
	)
}

type view struct {
	Logo       string `json:"logo"`
	LogoDark   string `json:"logo_dark"`
	Favicon    string `json:"favicon"`
	BrandColor string `json:"brand_color"`
}

func Edit(r *web.Request) *web.Response {
	identity, err := actions.Settings[settings.Identity](r)
	if err != nil {
		return web.Fail(err)
	}
	var v view
	v.BrandColor = identity.BrandColor
	for target, file := range map[*string]settings.File{&v.Logo: identity.Logo, &v.LogoDark: identity.LogoDark, &v.Favicon: identity.Favicon} {
		if file.Empty() {
			continue
		}
		if *target, err = actions.FileURL(r, file.Disk, file.Path); err != nil {
			return web.Fail(err)
		}
	}

	head.Merge(r, head.Head{Title: i18n.T(r, "Site settings")})

	return inertia.Render("site-settings/Identity", inertia.Props{"identity": v})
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

	next := current
	next.BrandColor = form.BrandColor
	var replaced []settings.File
	for _, slot := range []struct {
		file   *settings.File
		upload *web.Upload
		remove bool
	}{
		{&next.Logo, form.Logo, form.RemoveLogo},
		{&next.LogoDark, form.LogoDark, form.RemoveLogoDark},
		{&next.Favicon, form.Favicon, form.RemoveFavicon},
	} {
		if slot.upload == nil && !slot.remove {
			continue
		}
		if !slot.file.Empty() {
			replaced = append(replaced, *slot.file)
		}
		*slot.file = settings.File{}
		if slot.upload != nil {
			if *slot.file, err = store(r, slot.upload); err != nil {
				return web.Fail(err)
			}
		}
	}

	if err := actions.SaveSettings(r, next); err != nil {
		return web.Fail(err)
	}
	for _, old := range replaced {
		_ = actions.DeleteFile(r, old.Disk, old.Path)
	}

	inertia.Flash(r, "toast", i18n.T(r, "Settings saved."))

	return web.RedirectRoute("site-settings.identity.edit")
}

func store(ctx context.Context, upload *web.Upload) (settings.File, error) {
	disk, name, err := actions.MediaDisk(ctx)
	if err != nil {
		return settings.File{}, err
	}
	path, err := upload.Store(ctx, disk, "identity")

	return settings.File{Disk: name, Path: path}, err
}
