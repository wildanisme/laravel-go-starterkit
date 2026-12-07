package passwordresets

import (
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/audit"
	"app/i18n"
	"app/models"
)

type NewPassword struct {
	Token    string `json:"token"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *NewPassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Token, rule.Required),
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func Create(r *web.Request) *web.Response {
	token, email := r.PathValue("token"), r.URL.Query().Get("email")

	user, err := auth.ValidateResetToken[models.User](r, email, token)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		head.Merge(r, head.Head{Title: i18n.T(r, "Link expired")})

		return inertia.Render("auth/ResetLinkExpired")
	}

	head.Merge(r, head.Head{Title: i18n.T(r, "Reset password")})

	return inertia.Render("auth/ResetPassword", inertia.Props{"token": token, "email": email})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewPassword]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := auth.ResetPassword[models.User](r, form.Email, form.Token, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	err = audit.Record(r, audit.Entry{Event: "password-reset", Type: "users", ID: &user.ID, UserID: &user.ID})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", i18n.T(r, "Your password has been reset. You can log in now."))

	return web.RedirectRoute("login")
}
