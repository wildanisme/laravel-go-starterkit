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
	"app/services"
	"app/settings"
)

type GeneralForm struct {
	Name                    string             `json:"name"`
	NameTranslations        map[string]*string `json:"name_translations"`
	Tagline                 string             `json:"tagline"`
	TaglineTranslations     map[string]*string `json:"tagline_translations"`
	Description             string             `json:"description"`
	DescriptionTranslations map[string]*string `json:"description_translations"`
	Email                   string             `json:"email"`
	Phone                   string             `json:"phone"`
	Address                 string             `json:"address"`
}

func (f *GeneralForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.NameTranslations, rule.Max(20), rule.Each(rule.Max(100)).Label("name")).Label("name"),
		rule.Field(&f.Tagline, rule.Max(150)),
		rule.Field(&f.TaglineTranslations, rule.Max(20), rule.Each(rule.Max(150)).Label("tagline")).Label("tagline"),
		// Search engines show about 160 characters of a description.
		rule.Field(&f.Description, rule.Max(300)),
		rule.Field(&f.DescriptionTranslations, rule.Max(20), rule.Each(rule.Max(300)).Label("description")).Label("description"),
		rule.Field(&f.Email, rule.Email, rule.Max(255)),
		rule.Field(&f.Phone, rule.Max(30)),
		rule.Field(&f.Address, rule.Max(300)),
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

	codes := services.From(r).Translator.Codes()
	general := settings.General{
		Name:                    form.Name,
		NameTranslations:        i18n.Collect(form.NameTranslations, codes),
		Tagline:                 form.Tagline,
		TaglineTranslations:     i18n.Collect(form.TaglineTranslations, codes),
		Description:             form.Description,
		DescriptionTranslations: i18n.Collect(form.DescriptionTranslations, codes),
		Email:                   form.Email,
		Phone:                   form.Phone,
		Address:                 form.Address,
	}
	if err := actions.SaveSettings(r, general); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", i18n.T(r, "Settings saved."))

	return web.RedirectRoute("site-settings.general.edit")
}
