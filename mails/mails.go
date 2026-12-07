// Package mails holds the application's emails, each written in its
// recipient's language.
package mails

import (
	"context"

	"app/actions"
	"app/i18n"
	"app/models"
	"app/services"
)

// For returns ctx speaking user's language: the one they chose, while it is
// still offered, or else the default. It is never the sender's language, so
// a reset link someone else asks for still reaches the owner in theirs.
// Outside a request, as in a job, the translations may not be loaded yet,
// so it refreshes them first.
func For(ctx context.Context, user *models.User) (context.Context, error) {
	if err := actions.RefreshTranslations(ctx); err != nil {
		return ctx, err
	}

	translator := services.From(ctx).Translator
	locale := translator.Default()
	if user.Locale != nil {
		for _, language := range translator.Languages() {
			if language.Code == *user.Locale {
				locale = language.Code
			}
		}
	}

	return i18n.With(ctx, translator, locale), nil
}
