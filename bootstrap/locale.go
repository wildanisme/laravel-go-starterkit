package bootstrap

import (
	"errors"
	"strings"

	"go.laravel.com/web"

	"app/services"
)

// translateErrors puts validation messages into the request's language. The
// framework renders them in English and has no hook for other languages,
// so they're translated here, on their one way out, before the form is sent
// back with them...
func translateErrors(r *web.Request, err error) *web.Response {
	invalid, ok := errors.AsType[*web.InputError](err)
	if !ok {
		return nil
	}

	locale := requestLocale(r)
	translator := services.From(r).Translator
	for i := range invalid.Fields {
		for j, message := range invalid.Fields[i].Messages {
			invalid.Fields[i].Messages[j] = translator.Validation(locale, message)
		}
	}

	return nil
}

// requestLocale is a stand-in until locales are resolved properly (11.2).
func requestLocale(r *web.Request) string {
	tag, _, _ := strings.Cut(r.Header.Get("Accept-Language"), ",")
	base, _, _ := strings.Cut(strings.TrimSpace(tag), "-")

	return strings.ToLower(base)
}
