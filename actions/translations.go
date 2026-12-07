package actions

import (
	"context"
	"crypto/rand"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/model"

	"app/i18n"
	"app/models"
	"app/services"
)

// translationsVersionKey holds a token that changes whenever a language or
// a translation does. Each process compares it with the token it loaded,
// so an edit reaches every server on its next request, for the price of
// one cache read...
const translationsVersionKey = "i18n:version"

// RefreshTranslations reloads the languages and the edited translations
// when they changed since this process last loaded them.
func RefreshTranslations(ctx context.Context) error {
	translator := services.From(ctx).Translator

	version, _, err := cache.Get[string](ctx, translationsVersionKey)
	if err != nil {
		return err
	}
	if loaded, ok := translator.Version(); ok && loaded == version {
		return nil
	}

	active, err := models.ActiveLanguages(ctx)
	if err != nil {
		return err
	}
	var languages []i18n.Language
	var codes []string
	for _, language := range active {
		languages = append(languages, i18n.Language{Code: language.Code, Name: language.Name, Default: language.IsDefault})
		codes = append(codes, language.Code)
	}

	var overrides []i18n.Override
	if len(codes) > 0 {
		rows, err := model.Query[models.Translation]().WhereIn("locale", codes).Get(ctx)
		if err != nil {
			return err
		}
		for _, row := range rows {
			overrides = append(overrides, i18n.Override{Locale: row.Locale, Group: row.GroupName, Source: row.Source, Value: row.Value})
		}
	}

	translator.Reload(version, languages, overrides)

	return nil
}

// TouchTranslations tells every process to reload on its next request.
// Call it after changing a language or a translation.
func TouchTranslations(ctx context.Context) error {
	return cache.Put(ctx, translationsVersionKey, rand.Text(), 10*365*24*time.Hour)
}
