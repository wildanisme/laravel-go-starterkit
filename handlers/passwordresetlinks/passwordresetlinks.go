package passwordresetlinks

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/i18n"
	"app/mails"
	"app/models"
)

type ForgotPassword struct {
	Email string `json:"email" transform:"lowercase"`
}

func (f *ForgotPassword) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email))
}

func Create(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: i18n.T(r, "Forgot password")})

	return inertia.Render("auth/ForgotPassword")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ForgotPassword]()
	if err != nil {
		return web.Fail(err)
	}

	err = auth.SendResetLinkWith(r, form.Email, func(ctx context.Context, user *models.User, link string) error {
		message, err := mails.NewResetPassword(ctx, user, link)
		if err != nil {
			return err
		}

		return mail.To(user).Queue(ctx, message)
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", i18n.T(r, "If that email has an account, we've sent it a password reset link."))

	return web.Back()
}
