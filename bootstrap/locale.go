package bootstrap

import (
	"errors"

	"go.laravel.com/web"

	"app/i18n"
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

	translator := services.From(r).Translator
	locale := i18n.Locale(r, translator.Default())
	for i := range invalid.Fields {
		for j, message := range invalid.Fields[i].Messages {
			invalid.Fields[i].Messages[j] = translator.Validation(locale, message)
		}
	}

	return nil
}
