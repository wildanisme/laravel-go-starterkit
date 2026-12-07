// Package translationexports downloads a language's translations as JSON.
package translationexports

import (
	"encoding/json"
	"io"
	"slices"

	"go.laravel.com/web"

	"app/i18n"
	"app/services"
)

// Show downloads every translation of a language as it reads now, the
// shipped text with the admins' edits laid over it, in the format of
// resources/lang/<code>.json, so it can ship with the next release or be
// imported into another installation.
func Show(r *web.Request) *web.Response {
	translator := services.From(r).Translator
	locale := r.PathValue("locale")
	if !slices.Contains(translator.Codes(), locale) {
		return web.Abort(404)
	}

	dictionary := i18n.Dictionary{}
	for _, group := range i18n.Groups {
		if texts := translator.Own(locale, group); len(texts) > 0 {
			dictionary[group] = texts
		}
	}

	return web.StreamDownload(locale+".json", func(w io.Writer) error {
		encoder := json.NewEncoder(w)
		encoder.SetIndent("", "  ")
		encoder.SetEscapeHTML(false)

		return encoder.Encode(dictionary)
	})
}
