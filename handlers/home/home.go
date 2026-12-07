// Package home shows the public site's front page.
package home

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
)

func Show(r *web.Request) *web.Response {
	props, err := actions.PublicPage(r, nil)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("public/Home", props)
}
