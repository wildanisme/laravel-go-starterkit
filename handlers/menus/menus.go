package menus

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/i18n"
	"app/models"
	"app/services"
)

// managementMenu is the menu for this page; hiding it would lock admins out
// of the screen they need to bring it back...
const managementMenu = "menus"

var slug = `^[a-z0-9]+(-[a-z0-9]+)*$`

type Filters struct {
	Trashed bool `json:"trashed"`
}

type MenuForm struct {
	ParentID *int64 `json:"parent_id"`
	Key      string `json:"key"`
	Title    string `json:"title"`
	// TitleTranslations holds the title in each offered language; a blank
	// one falls back to Title.
	TitleTranslations map[string]*string `json:"title_translations"`
	Icon              *string            `json:"icon"`
	Path              *string            `json:"path"`
	SortOrder         int64              `json:"sort_order"`
	IsActive          bool               `json:"is_active"`

	// CreateViewPermission only applies when creating a page menu, which
	// stays out of the sidebar until some role holds <key>.view...
	CreateViewPermission bool `json:"create_view_permission"`

	menu   *models.Menu
	titles i18n.Translations
}

func (f *MenuForm) Rules() validation.Rules {
	var except int64
	if f.menu != nil {
		except = f.menu.ID
	}
	parent := model.Exists[models.Menu]().
		WhereGroup(func(q *model.Builder[models.Menu]) *model.Builder[models.Menu] {
			return q.WhereNull("parent_id").WhereNull("path").WhereNull("deleted_at").WhereNe("id", except)
		}).
		Message("Pick a top-level group (a menu without a path) as the parent.")
	key := []validation.Rule{rule.Required, rule.Max(50), rule.Regex(slug).Message("Use lowercase letters, numbers, and dashes only."), model.Unique[models.Menu]()}
	if f.menu != nil {
		key = nil
	}

	return validation.For(f,
		rule.Field(&f.ParentID, parent).Label("parent menu"),
		rule.Field(&f.Key, key...),
		rule.Field(&f.Title, rule.Required, rule.Max(100)),
		rule.Field(&f.TitleTranslations, rule.Max(20), rule.Each(rule.Max(100)).Label("title")),
		rule.Field(&f.Icon, rule.Max(50), rule.Regex(`^[A-Z][A-Za-z0-9]*$`).Message("Pick an icon from the list.")),
		rule.Field(&f.Path, rule.When(f.ParentID != nil, rule.Required), rule.Max(255), rule.Regex(`^/[A-Za-z0-9/_-]*$`).Message("Paths start with a slash, like /reports.")),
		rule.Field(&f.SortOrder, rule.Min(0), rule.Max(100000)),
	)
}

func (f *MenuForm) values() db.Values {
	return db.Values{
		"parent_id":          f.ParentID,
		"title":              f.Title,
		"title_translations": db.JSON[i18n.Translations]{V: f.titles},
		"icon":               blankToNil(f.Icon),
		"path":               blankToNil(f.Path),
		"sort_order":         f.SortOrder,
		"is_active":          f.IsActive,
	}
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.Menu]().Scope(models.WithoutTrashed)
	if filters.Trashed {
		query = model.Query[models.Menu]().Scope(models.OnlyTrashed)
	}
	menus, err := query.With("permissions").OrderBy("sort_order").OrderBy("id").Get(r)
	models.LocalizeMenus(r, menus)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: i18n.T(r, "Menus")})

	return inertia.Render("menus/Index", inertia.Props{"menus": nonNil(menus), "filters": filters})
}

func Create(r *web.Request) *web.Response {
	parents, err := parentOptions(r, 0)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: i18n.T(r, "New menu")})

	return inertia.Render("menus/Create", inertia.Props{"parents": parents})
}

func Store(r *web.Request) *web.Response {
	var form MenuForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	form.titles = i18n.Collect(form.TitleTranslations, services.From(r).Translator.Codes())
	menu := models.Menu{
		ParentID:          form.ParentID,
		Key:               form.Key,
		Title:             form.Title,
		TitleTranslations: db.JSON[i18n.Translations]{V: form.titles},
		Icon:              blankToNil(form.Icon),
		Path:              blankToNil(form.Path),
		SortOrder:         form.SortOrder,
		IsActive:          &form.IsActive,
	}
	err := db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &menu); err != nil {
			return err
		}
		if menu.Path == nil || !form.CreateViewPermission {
			return nil
		}

		return actions.EnsureMenuPermissions(ctx, &menu, []string{"view"})
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", i18n.T(r, "Menu created."))

	return web.RedirectRoute("menus.index")
}

func Edit(r *web.Request) *web.Response {
	menu, err := model.Query[models.Menu]().Scope(models.WithoutTrashed).With("permissions").FromRoute(r, "menu")
	if err != nil {
		return web.Fail(err)
	}
	parents, err := parentOptions(r, menu.ID)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: i18n.T(r, "Edit :name", i18n.Args{"name": menu.TitleTranslations.V.In(r, menu.Title)})})

	return inertia.Render("menus/Edit", inertia.Props{"menu": menu, "parents": parents})
}

func Update(r *web.Request) *web.Response {
	menu, err := model.Query[models.Menu]().Scope(models.WithoutTrashed).FromRoute(r, "menu")
	if err != nil {
		return web.Fail(err)
	}

	form := MenuForm{menu: &menu}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}
	if menu.Key == managementMenu && !form.IsActive {
		return web.Invalid("is_active", i18n.T(r, "The Menus menu must stay active, or no one could manage menus."))
	}
	if res := guardShape(r, &menu, &form); res != nil {
		return res
	}

	form.titles = i18n.Collect(form.TitleTranslations, services.From(r).Translator.Codes())
	if err := model.Update(r, &menu, form.values()); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", i18n.T(r, "Menu updated."))

	return web.RedirectRoute("menus.index")
}

func Destroy(r *web.Request) *web.Response {
	menu, err := model.Query[models.Menu]().Scope(models.WithoutTrashed).FromRoute(r, "menu")
	if err != nil {
		return web.Fail(err)
	}
	if menu.Key == managementMenu {
		return web.Invalid("menu", i18n.T(r, "The Menus menu cannot be moved to trash, or no one could manage menus."))
	}

	if err := actions.SoftDelete(r, &menu); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", i18n.T(r, "Menu moved to trash."))

	return web.Back()
}

// guardShape keeps the two kinds of menu apart: a group has children and no
// path or permissions, while a page has a path and may own permissions...
func guardShape(r *web.Request, menu *models.Menu, form *MenuForm) *web.Response {
	hasChildren, err := model.Related[models.Menu](menu, "children").Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if hasChildren && blankToNil(form.Path) != nil {
		return web.Invalid("path", i18n.T(r, "This menu is a group for other menus, so it cannot have a path."))
	}

	if blankToNil(form.Path) == nil {
		hasPermissions, err := model.Related[models.Permission](menu, "permissions").Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if hasPermissions {
			return web.Invalid("path", i18n.T(r, "Delete this menu's permissions before turning it into a group."))
		}
	}

	return nil
}

func parentOptions(r *web.Request, except int64) ([]models.Menu, error) {
	menus, err := model.Query[models.Menu]().
		Scope(models.WithoutTrashed).
		WhereNull("parent_id").
		WhereNull("path").
		WhereNe("id", except).
		OrderBy("sort_order").
		OrderBy("id").
		Get(r)
	models.LocalizeMenus(r, menus)

	return nonNil(menus), err
}

func blankToNil(value *string) *string {
	if value == nil || *value == "" {
		return nil
	}

	return value
}

func nonNil(menus []models.Menu) []models.Menu {
	if menus == nil {
		return []models.Menu{}
	}

	return menus
}
