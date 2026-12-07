// Package sitesettings opens the Site settings page on its first section.
package sitesettings

import "go.laravel.com/web"

func Index(r *web.Request) *web.Response {
	return web.RedirectRoute("site-settings.general.edit")
}
