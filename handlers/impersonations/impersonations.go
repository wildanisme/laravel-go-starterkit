package impersonations

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	if _, ok := actions.Impersonator(r); ok {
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

	inertia.Flash(r, "toast", "You're now signed in as "+target.Name+".")

	return web.RedirectRoute("dashboard")
}

func Destroy(r *web.Request) *web.Response {
	if _, ok := actions.Impersonator(r); !ok {
		return web.Abort(http.StatusForbidden)
	}

	restored, err := actions.StopImpersonating(r)
	if err != nil {
		return web.Fail(err)
	}
	if !restored {
		return web.RedirectRoute("login")
	}

	inertia.Flash(r, "toast", "You're back in your own account.")

	return web.RedirectRoute("users.index")
}
