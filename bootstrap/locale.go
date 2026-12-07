package bootstrap

import (
	"errors"

	"go.laravel.com/web"

	"app/i18n"
	"app/models"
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

	locale := i18n.Locale(r, models.FallbackLocale)
	translator := services.From(r).Translator
	for i := range invalid.Fields {
		for j, message := range invalid.Fields[i].Messages {
			invalid.Fields[i].Messages[j] = translator.Validation(locale, message)
		}
	}

	return nil
}

type languageChoice struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// languageChoices lists what a language switcher offers, default first.
func languageChoices(r *web.Request) ([]languageChoice, error) {
	languages, err := models.ActiveLanguages(r)
	if err != nil {
		return nil, err
	}

	choices := []languageChoice{}
	for _, language := range languages {
		choices = append(choices, languageChoice{Code: language.Code, Name: language.Name})
	}

	return choices, nil
}
