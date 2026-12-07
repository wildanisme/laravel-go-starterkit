package othersessions

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/audit"
	"app/i18n"
	"app/models"
)

type LogoutOtherDevices struct {
	Password string `json:"password"`
}

func (f *LogoutOtherDevices) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required, auth.CurrentPassword))
}

// Destroy re-saves the current password, which changes its hash and so
// signs out every other session and remember-me cookie...
func Destroy(r *web.Request) *web.Response {
	form, err := r.ValidateIn[LogoutOtherDevices]("logoutOtherDevices")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if err := audit.Record(r, audit.Entry{Event: "logout-other-devices", Type: "users", ID: &user.ID}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", i18n.T(r, "You're logged out on your other devices."))

	return web.Back()
}
