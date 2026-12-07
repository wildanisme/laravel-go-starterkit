package profile

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/i18n"
	"app/models"
)

type ProfileForm struct {
	Name            string `json:"name"`
	Email           string `json:"email" transform:"lowercase"`
	CurrentPassword string `json:"current_password"`

	user *models.User
}

func (f *ProfileForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]().Ignore(f.user)),
		// A new email can receive password reset links, so changing it takes
		// the password: a borrowed session must not be able to take over the
		// account...
		rule.Field(&f.CurrentPassword, rule.When(f.changesEmail(), rule.Required, auth.CurrentPassword)),
	)
}

func (f *ProfileForm) changesEmail() bool {
	return !strings.EqualFold(strings.TrimSpace(f.Email), f.user.Email)
}

type DeleteAccount struct {
	Password string `json:"password"`
}

func (f *DeleteAccount) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required, auth.CurrentPassword))
}

func Edit(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: i18n.T(r, "Profile")})

	return inertia.Render("profile/Edit", nil)
}

func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	form := ProfileForm{user: user}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, user, db.Values{"name": form.Name, "email": form.Email}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", i18n.T(r, "Profile updated."))

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	if _, err := r.ValidateIn[DeleteAccount]("deleteAccount"); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	last, err := actions.IsLastSuperAdmin(r, user)
	if err != nil {
		return web.Fail(err)
	}
	if last {
		return web.Invalid("password", i18n.T(r, "You are the last super admin. Make someone else a super admin first."))
	}

	if err := actions.SoftDelete(r, user); err != nil {
		return web.Fail(err)
	}
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.RedirectRoute("login")
}
