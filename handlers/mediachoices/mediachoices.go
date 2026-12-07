// Package mediachoices lists media library files for the media picker,
// which other forms open to pick a file.
package mediachoices

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Filters struct {
	Search string `json:"search"`
	Type   string `json:"type"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Search, rule.Max(100)),
		rule.Field(&f.Type, rule.In(models.MediaKinds...)),
	)
}

// Index returns a page of files as JSON, newest first.
func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	page, err := model.Query[models.Media]().
		Scope(models.MediaMatching(filters.Search, filters.Type)).
		OrderByDesc("id").
		Paginate(r, r.Page(24))
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.MediaURLs(r, page.Items()); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": page.Items(), "has_more": page.HasMorePages()})
}
