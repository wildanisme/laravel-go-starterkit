package impersonations

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/i18n"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	if _, ok := models.Impersonator(r); ok {
		return web.Abort(http.StatusForbidden)
	}

	target, err := model.Query[models.User]().Scope(models.WithoutTrashed).FromRoute(r, "user")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.Impersonate(&target)); err != nil {
		return web.Fail(err)
	}

	if err := actions.StartImpersonating(r, &target); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", i18n.T(r, "You're now signed in as :name.", i18n.Args{"name": target.Name}))

	return web.RedirectRoute("dashboard")
}

func Destroy(r *web.Request) *web.Response {
	if _, ok := models.Impersonator(r); !ok {
		return web.Abort(http.StatusForbidden)
	}

	admin, err := actions.StopImpersonating(r)
	if err != nil {
		return web.Fail(err)
	}
	if admin == nil {
		return web.RedirectRoute("login")
	}

	inertia.Flash(r, "toast", i18n.T(r, "You're back in your own account."))

	return web.RedirectRoute("users.index")
}
