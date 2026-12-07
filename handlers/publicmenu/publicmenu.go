// Package publicmenu manages the links in the public site's navigation.
package publicmenu

import (
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/i18n"
	"app/models"
	"app/services"
)

// A link is a path on this site, such as /about or /news?page=2, or an
// address elsewhere over https.
const link = `^(/[A-Za-z0-9/_.~%?=&#+-]*|https://[^\s]+)$`

type ItemForm struct {
	ParentID          *int64             `json:"parent_id"`
	Label             string             `json:"label"`
	LabelTranslations map[string]*string `json:"label_translations"`
	URL               string             `json:"url"`
	SortOrder         int                `json:"sort_order"`
	IsActive          bool               `json:"is_active"`

	item *models.PublicMenuItem
}

func (f *ItemForm) Rules() validation.Rules {
	var except int64
	if f.item != nil {
		except = f.item.ID
	}
	parent := model.Exists[models.PublicMenuItem]().
		WhereGroup(func(q *model.Builder[models.PublicMenuItem]) *model.Builder[models.PublicMenuItem] {
			return q.WhereNull("parent_id").WhereNe("id", except)
		}).
		Message("Pick a top-level item as the parent.")

	return validation.For(f,
		rule.Field(&f.ParentID, parent).Label("parent item"),
		rule.Field(&f.Label, rule.Required, rule.Max(100)),
		rule.Field(&f.LabelTranslations, rule.Max(20), rule.Each(rule.Max(100)).Label("label")).Label("label"),
		rule.Field(&f.URL, rule.Required, rule.Max(500), rule.Regex(link).Message("Use a path on this site, like /about, or an address starting with https://.")).Label("link"),
		rule.Field(&f.SortOrder, rule.Min(0), rule.Max(100000)),
	)
}

func (f *ItemForm) values(r *web.Request) db.Values {
	return db.Values{
		"parent_id":          f.ParentID,
		"label":              f.Label,
		"label_translations": db.JSON[i18n.Translations]{V: i18n.Collect(f.LabelTranslations, services.From(r).Translator.Codes())},
		"url":                f.URL,
		"sort_order":         f.SortOrder,
		"is_active":          f.IsActive,
	}
}

func Index(r *web.Request) *web.Response {
	items, err := model.Query[models.PublicMenuItem]().OrderBy("sort_order").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if items == nil {
		items = []models.PublicMenuItem{}
	}

	head.Merge(r, head.Head{Title: i18n.T(r, "Public menu")})

	return inertia.Render("public-menu/Index", inertia.Props{"items": items})
}

func Create(r *web.Request) *web.Response {
	parents, err := parentOptions(r, 0)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: i18n.T(r, "New menu item")})

	return inertia.Render("public-menu/Create", inertia.Props{"parents": parents})
}

func Store(r *web.Request) *web.Response {
	var form ItemForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	item := models.PublicMenuItem{
		ParentID:          form.ParentID,
		Label:             form.Label,
		LabelTranslations: db.JSON[i18n.Translations]{V: i18n.Collect(form.LabelTranslations, services.From(r).Translator.Codes())},
		URL:               form.URL,
		SortOrder:         form.SortOrder,
		IsActive:          form.IsActive,
	}
	if err := model.Create(r, &item); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", i18n.T(r, "Menu item created."))

	return web.RedirectRoute("public-menu.index")
}

func Edit(r *web.Request) *web.Response {
	item, err := model.FromRoute[models.PublicMenuItem](r, "item")
	if err != nil {
		return web.Fail(err)
	}
	parents, err := parentOptions(r, item.ID)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: i18n.T(r, "Edit :name", i18n.Args{"name": item.Label})})

	return inertia.Render("public-menu/Edit", inertia.Props{"item": item, "parents": parents})
}

func Update(r *web.Request) *web.Response {
	item, err := model.FromRoute[models.PublicMenuItem](r, "item")
	if err != nil {
		return web.Fail(err)
	}

	form := ItemForm{item: &item}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}
	if form.ParentID != nil {
		hasChildren, err := model.Query[models.PublicMenuItem]().WhereEq("parent_id", item.ID).Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if hasChildren {
			return web.Invalid("parent_id", i18n.T(r, "This item holds other items, so it stays at the top level."))
		}
	}

	if err := model.Update(r, &item, form.values(r)); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", i18n.T(r, "Menu item updated."))

	return web.RedirectRoute("public-menu.index")
}

// Destroy deletes the item and the items under it.
func Destroy(r *web.Request) *web.Response {
	item, err := model.FromRoute[models.PublicMenuItem](r, "item")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &item); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", i18n.T(r, "Menu item deleted."))

	return web.Back()
}

func parentOptions(r *web.Request, except int64) ([]models.PublicMenuItem, error) {
	items, err := model.Query[models.PublicMenuItem]().
		WhereNull("parent_id").
		WhereNe("id", except).
		OrderBy("sort_order").
		OrderBy("id").
		Get(r)
	if items == nil {
		items = []models.PublicMenuItem{}
	}

	return items, err
}
