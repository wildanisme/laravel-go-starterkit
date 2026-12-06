package sessions

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/audit"
	"app/models"
)

var loginLimit = rate.PerMinute(5)

type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

func Create(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Log in"})

	return inertia.Render("auth/Login")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	key := "login:" + form.Email + "|" + r.IP()
	if _, err := rate.Check(r, key, loginLimit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("email", "Too many login attempts. Please try again later."))
		}

		return web.Fail(err)
	}

	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		_ = rate.Hit(r, key, loginLimit)

		return web.Invalid("email", "These credentials do not match our records.")
	}
	if !user.Active() {
		return web.Invalid("email", "This account has been deactivated.")
	}

	_ = rate.Clear(r, key)

	if err := auth.Login(r, user, form.Remember); err != nil {
		return web.Fail(err)
	}

	err = audit.Record(r, audit.Entry{Event: "login", Type: "users", ID: &user.ID, UserID: &user.ID})
	if err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("dashboard")
}

// Destroy logs out. While impersonating it first hands the session back to
// the super-admin, so it is their logout that is recorded and their
// remember-me cookies that are revoked, never the impersonated user's...
func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if _, ok := models.Impersonator(r); ok {
		admin, err := actions.StopImpersonating(r)
		if err != nil {
			return web.Fail(err)
		}
		if admin == nil {
			return web.RedirectRoute("login")
		}
		user = admin
	}
	err := audit.Record(r, audit.Entry{Event: "logout", Type: "users", ID: &user.ID, UserID: &user.ID})
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.RedirectRoute("login")
}
