// Package home shows the public site's front page.
package home

import (
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
)

func Show(r *web.Request) *web.Response {
	props, err := actions.PublicPage(r, nil)
	if err != nil {
		return web.Fail(err)
	}

	// The front page goes by the site's name alone, and its tagline.
	site, err := actions.SiteIdentity(r)
	if err != nil {
		return web.Fail(err)
	}
	title := site.Name
	if site.Tagline != "" {
		title += " · " + site.Tagline
	}
	head.Merge(r, head.Head{Title: title, TitleTemplate: "%s"})

	return inertia.Render("public/Home", props)
}
