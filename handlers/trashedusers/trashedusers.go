package trashedusers

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/i18n"
	"app/models"
)

func Update(r *web.Request) *web.Response {
	user, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.Restore(r, &user); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", i18n.T(r, "User restored."))

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	user, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &user); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", i18n.T(r, "User permanently deleted."))

	return web.Back()
}

func find(r *web.Request) (models.User, error) {
	user, err := model.Query[models.User]().Scope(models.OnlyTrashed).FromRoute(r, "user")
	if err != nil {
		return user, err
	}

	return user, auth.Authorize(r, models.ManageUser(&user))
}
