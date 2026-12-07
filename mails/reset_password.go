package mails

import (
	"context"

	"go.laravel.com/mail"

	"app/actions"
	"app/i18n"
	"app/models"
)

// resetMinutes is how long the framework keeps a reset link valid.
const resetMinutes = 60

// ResetPassword carries a reset link, with its text already translated:
// mail is built on the queue worker, after the request that sent it.
type ResetPassword struct {
	Lang    string
	Site    string
	URL     string
	Subject string
	Intro   string
	Button  string
	Expiry  string
	Subcopy string
	Footer  string
}

func NewResetPassword(ctx context.Context, user *models.User, link string) (ResetPassword, error) {
	ctx, err := For(ctx, user)
	if err != nil {
		return ResetPassword{}, err
	}
	site, err := actions.SiteIdentity(ctx)
	if err != nil {
		return ResetPassword{}, err
	}
	app := i18n.Args{"app": site.Name}

	return ResetPassword{
		Lang:    i18n.Locale(ctx, i18n.SourceLocale),
		Site:    site.Name,
		URL:     link,
		Subject: i18n.T(ctx, "Reset your password"),
		Intro:   i18n.T(ctx, "We received a request to reset the password for your :app account. Use the button below to choose a new password.", app),
		Button:  i18n.T(ctx, "Reset password"),
		Expiry: i18n.T(ctx, "This link expires in :minutes minutes. If you didn't ask to reset your password, you can ignore this email.",
			i18n.Args{"minutes": resetMinutes}),
		Subcopy: i18n.T(ctx, "If the button doesn't work, paste this URL into your browser:"),
		Footer:  i18n.T(ctx, "© :app. All rights reserved.", app),
	}, nil
}

func (m ResetPassword) Build() mail.Message {
	return mail.Message{Subject: m.Subject, View: "mails.reset-password", Data: m}
}
