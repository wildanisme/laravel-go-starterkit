package roles

import (
	"slices"

	"go.laravel.com/auth"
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
)

type Filters struct {
	Search string `json:"search"`
}

type RoleForm struct {
	Name          string  `json:"name"`
	Label         string  `json:"label"`
	PermissionIDs []int64 `json:"permission_ids"`

	role *models.Role
}

func (f *RoleForm) Rules() validation.Rules {
	unique := model.Unique[models.Role]()
	if f.role != nil {
		unique = unique.Ignore(f.role)
	}

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(50), rule.Regex(`^[a-z0-9]+(-[a-z0-9]+)*$`).Message("Use lowercase letters, numbers, and dashes only."), unique),
		rule.Field(&f.Label, rule.Required, rule.Max(100)),
		rule.Field(&f.PermissionIDs, rule.Max(500), rule.Each(rule.Distinct, model.Exists[models.Permission]()).Label("permission")).Label("permissions"),
	)
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	roles, err := model.Query[models.Role]().
		WithCount("users").
		WithCount("permissions").
		When(filters.Search != "", func(q *model.Builder[models.Role]) *model.Builder[models.Role] {
			return q.WhereGroup(func(q *model.Builder[models.Role]) *model.Builder[models.Role] {
				return q.WhereLike("name", "%"+filters.Search+"%", false).
					OrWhereLike("label", "%"+filters.Search+"%", false)
			})
		}).
		OrderBy("label").
		OrderBy("id").
		Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: i18n.T(r, "Roles")})

	return inertia.Render("roles/Index", inertia.Props{
		"roles":   roles.WithQueryString().OnEachSide(1),
		"filters": filters,
		"locked":  []string{models.SuperAdminRole, models.DefaultRole},
	})
}

func Create(r *web.Request) *web.Response {
	menus, err := permissionMatrix(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: i18n.T(r, "New role")})

	return inertia.Render("roles/Create", inertia.Props{"menus": menus})
}

func Store(r *web.Request) *web.Response {
	var form RoleForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}
	if res := guardPermissions(r, form.PermissionIDs); res != nil {
		return res
	}

	var role models.Role
	err := actions.SaveRole(r, &role, db.Values{"name": form.Name, "label": form.Label}, form.PermissionIDs)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", i18n.T(r, "Role created."))

	return web.RedirectRoute("roles.index")
}

func Edit(r *web.Request) *web.Response {
	role, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	permissionIDs, err := model.Related[models.Permission](&role, "permissions").Pluck[int64](r, "permissions.id")
	if err != nil {
		return web.Fail(err)
	}
	menus, err := permissionMatrix(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: i18n.T(r, "Edit :name", i18n.Args{"name": role.Label})})

	return inertia.Render("roles/Edit", inertia.Props{
		"role":          role,
		"permissionIds": nonNil(permissionIDs),
		"menus":         menus,
	})
}

func Update(r *web.Request) *web.Response {
	role, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	form := RoleForm{role: &role}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}
	if role.Name == models.DefaultRole && form.Name != role.Name {
		return web.Invalid("name", i18n.T(r, "New users get this role, so its name cannot change."))
	}
	if res := guardPermissions(r, form.PermissionIDs); res != nil {
		return res
	}

	err = actions.SaveRole(r, &role, db.Values{"name": form.Name, "label": form.Label}, form.PermissionIDs)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", i18n.T(r, "Role updated."))

	return web.RedirectRoute("roles.index")
}

func Destroy(r *web.Request) *web.Response {
	role, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	if role.Name == models.DefaultRole {
		return web.Invalid("role", i18n.T(r, "New users get this role, so it cannot be deleted."))
	}

	inUse, err := model.Related[models.User](&role, "users").Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if inUse {
		return web.Invalid("role", i18n.T(r, "Remove this role from its users before deleting it."))
	}

	if err := model.Delete(r, &role); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", i18n.T(r, "Role deleted."))

	return web.Back()
}

func find(r *web.Request) (models.Role, error) {
	role, err := model.FromRoute[models.Role](r, "role")
	if err != nil {
		return role, err
	}
	if role.Name == models.SuperAdminRole {
		return role, auth.Deny(i18n.T(r, "The super admin role always has every permission and cannot be changed."))
	}

	return role, nil
}

// guardPermissions stops admins from granting permissions they don't hold
// themselves, which would let them escalate their own role...
func guardPermissions(r *web.Request, permissionIDs []int64) *web.Response {
	access, err := models.CurrentAccess(r)
	if err != nil {
		return web.Fail(err)
	}
	if access.IsSuperAdmin() || len(permissionIDs) == 0 {
		return nil
	}

	names, err := model.Query[models.Permission]().WhereIn("id", anySlice(permissionIDs)).Pluck[string](r, "name")
	if err != nil {
		return web.Fail(err)
	}
	for _, name := range names {
		if !slices.Contains(access.Permissions, name) {
			return web.Invalid("permission_ids", i18n.T(r, "You can only grant permissions you have yourself (:name).", i18n.Args{"name": name}))
		}
	}

	return nil
}

func permissionMatrix(r *web.Request) ([]models.Menu, error) {
	menus, err := model.Query[models.Menu]().
		Scope(models.WithoutTrashed).
		Has("permissions").
		With("parent", "permissions").
		OrderBy("sort_order").
		OrderBy("id").
		Get(r)
	models.LocalizeMenus(r, menus)

	return menus, err
}

func anySlice(ids []int64) []any {
	values := make([]any, len(ids))
	for i, id := range ids {
		values[i] = id
	}

	return values
}

func nonNil(ids []int64) []int64 {
	if ids == nil {
		return []int64{}
	}

	return ids
}
