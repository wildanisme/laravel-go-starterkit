package trashedmenus

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Update(r *web.Request) *web.Response {
	menu, err := model.Query[models.Menu]().Scope(models.OnlyTrashed).FromRoute(r, "menu")
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.Restore(r, &menu); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Menu restored.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	menu, err := model.Query[models.Menu]().Scope(models.OnlyTrashed).FromRoute(r, "menu")
	if err != nil {
		return web.Fail(err)
	}

	hasChildren, err := model.Related[models.Menu](&menu, "children").Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if hasChildren {
		return web.Invalid("menu", "Delete or move this menu's children before deleting it permanently.")
	}

	if err := model.Delete(r, &menu); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Menu permanently deleted.")

	return web.Back()
}
