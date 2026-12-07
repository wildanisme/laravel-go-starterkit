package dashboard

import (
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/i18n"
)

func Show(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: i18n.T(r, "Dashboard")})

	return inertia.Render("Dashboard")
}
