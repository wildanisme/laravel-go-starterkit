// Package files serves the media library's lasting links.
package files

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Show sends the visitor on to the file wherever it is stored now. Content
// links here rather than to the file itself, so a link keeps working when
// the file moves to a bucket or back, and when a private bucket's own
// links expire: each visit gets a fresh one.
func Show(r *web.Request) *web.Response {
	media, err := model.FromRoute[models.Media](r, "media")
	if err != nil {
		return web.Fail(err)
	}

	url, err := actions.FileURL(r, media.Disk, media.Path)
	if err != nil {
		return web.Fail(err)
	}
	res := web.Redirect(url)
	res.Header.Set("Cache-Control", "no-cache")

	return res
}
