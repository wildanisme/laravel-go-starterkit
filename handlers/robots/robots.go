// Package robots tells search engines what to crawl.
package robots

import (
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/web"
)

// Show keeps crawlers out of the panel and points them at the sitemap.
// Outside production every page is off limits, so a staging copy never
// competes with the real site.
func Show(adminPrefix string) func(*web.Request) *web.Response {
	return func(r *web.Request) *web.Response {
		cfg := config.From(r)
		if cfg.App.Env != config.Production {
			return text("User-agent: *\nDisallow: /\n")
		}

		return text("User-agent: *\nDisallow: " + adminPrefix + "/\n\nSitemap: " + strings.TrimSuffix(cfg.App.URL, "/") + "/sitemap.xml\n")
	}
}

func text(body string) *web.Response {
	res := web.Text(body)
	res.Header.Set("Content-Type", "text/plain; charset=utf-8")

	return res
}
