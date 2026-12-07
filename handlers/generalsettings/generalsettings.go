// Package generalsettings edits the General section of the site settings.
package generalsettings

import (
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/i18n"
	"app/settings"
)

type GeneralForm struct {
	Name string `json:"name"`
}

func (f *GeneralForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
	)
}

func Edit(r *web.Request) *web.Response {
	general, err := actions.Settings[settings.General](r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: i18n.T(r, "Site settings")})

	return inertia.Render("site-settings/General", inertia.Props{"general": general})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[GeneralForm]()
	if err != nil {
		return web.Fail(err)
	}

	general, err := actions.Settings[settings.General](r)
	if err != nil {
		return web.Fail(err)
	}
	general.Name = form.Name
	if err := actions.SaveSettings(r, general); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", i18n.T(r, "Settings saved."))

	return web.RedirectRoute("site-settings.general.edit")
}
