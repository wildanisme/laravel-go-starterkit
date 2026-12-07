// Package locale switches the language the application is shown in.
package locale

import (
	"slices"

	"go.laravel.com/cookie"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/i18n"
	appmiddleware "app/middleware"
	"app/models"
	"app/services"
)

type LocaleForm struct {
	Locale string `json:"locale"`
}

func (f *LocaleForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Locale, rule.Required, rule.Max(12)))
}

// Update remembers the chosen language in a cookie, so the sign-in pages
// keep it too, and on the logged-in user's account, so it follows them to
// other devices. While impersonating, only the cookie changes: the choice
// is the super-admin's, not a change to the user's account...
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[LocaleForm]()
	if err != nil {
		return web.Fail(err)
	}

	languages := services.From(r).Translator.Languages()
	if !slices.ContainsFunc(languages, func(l i18n.Language) bool { return l.Code == form.Locale }) {
		return web.Invalid("locale", i18n.T(r, "Choose one of the available languages."))
	}

	_, impersonating := models.Impersonator(r)
	if user := models.CurrentUser(r); user != nil && !impersonating {
		if err := model.Update(r, user, db.Values{"locale": form.Locale}); err != nil {
			return web.Fail(err)
		}
	}

	return web.Back().WithCookie(cookie.Forever(appmiddleware.LocaleCookie, form.Locale))
}
