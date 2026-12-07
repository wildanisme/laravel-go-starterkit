package middleware

import (
	"go.laravel.com/web"

	"app/i18n"
	"app/models"
)

// LocaleCookie remembers the language a visitor chose before logging in.
const LocaleCookie = "locale"

// SetLocale picks the language each request is shown in: the logged-in
// user's choice, then the visitor's cookie, then their browser's languages,
// then the default. Only active languages count, so switching one off
// moves its users to the next choice rather than to a half-shown page.
type SetLocale struct{}

func (SetLocale) Handle(r *web.Request, next web.Next) *web.Response {
	languages, err := models.ActiveLanguages(r)
	if err != nil {
		return web.Fail(err)
	}

	return next(r.WithContext(i18n.WithLocale(r.Context(), resolveLocale(r, languages))))
}

func resolveLocale(r *web.Request, languages []models.Language) string {
	active := map[string]bool{}
	for _, language := range languages {
		active[language.Code] = true
	}

	var wanted []string
	if user := models.CurrentUser(r); user != nil && user.Locale != nil {
		wanted = append(wanted, *user.Locale)
	}
	if c, err := r.Cookie(LocaleCookie); err == nil {
		wanted = append(wanted, c.Value)
	}
	wanted = append(wanted, i18n.Preferred(r.Header.Get("Accept-Language"))...)

	for _, code := range wanted {
		if active[code] {
			return code
		}
	}
	for _, language := range languages {
		if language.IsDefault {
			return language.Code
		}
	}

	return models.FallbackLocale
}
