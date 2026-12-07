package middleware

import (
	"slices"
	"strings"

	"go.laravel.com/web"

	"app/actions"
	"app/i18n"
	"app/models"
	"app/services"
)

// LocaleCookie remembers the language a visitor chose before logging in.
const LocaleCookie = "locale"

// SetLocale picks the language each request is shown in: the logged-in
// user's choice, then the visitor's cookie (the other way round while
// impersonating), then their browser's languages, then the default. Only
// active languages count, so switching one off moves its users to the next
// choice rather than to a half-shown page.
//
// Pages outside the panel are the public site, whose address names the
// language instead; see [PublicLocale].
type SetLocale struct {
	AdminPrefix string
}

func (m SetLocale) Handle(r *web.Request, next web.Next) *web.Response {
	if err := actions.RefreshTranslations(r); err != nil {
		return web.Fail(err)
	}

	translator := services.From(r).Translator
	locale := resolveLocale(r, translator)
	if !strings.HasPrefix(r.URL.Path, m.AdminPrefix) {
		locale = publicLocale(r, translator)
	}

	return next(r.WithContext(i18n.With(r.Context(), translator, locale)))
}

func resolveLocale(r *web.Request, translator *i18n.Translator) string {
	active := map[string]bool{}
	for _, language := range translator.Languages() {
		active[language.Code] = true
	}

	var account, browser []string
	if user := models.CurrentUser(r); user != nil && user.Locale != nil {
		account = append(account, *user.Locale)
	}
	if c, err := r.Cookie(LocaleCookie); err == nil {
		browser = append(browser, c.Value)
	}

	// A super-admin impersonating someone keeps their own language, which
	// the switcher stores only in this browser's cookie...
	wanted := slices.Concat(account, browser)
	if _, impersonating := models.Impersonator(r); impersonating {
		wanted = slices.Concat(browser, account)
	}
	wanted = append(wanted, i18n.Preferred(r.Header.Get("Accept-Language"))...)

	for _, code := range wanted {
		if active[code] {
			return code
		}
	}

	return translator.Default()
}
