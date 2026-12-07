package users

import (
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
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
	Search  string `json:"search"`
	Role    int64  `json:"role"`
	Status  string `json:"status"`
	Trashed bool   `json:"trashed"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Search, rule.Max(100)),
		rule.Field(&f.Status, rule.When(f.Status != "", rule.In("active", "inactive"))),
	)
}

type UserForm struct {
	Name                 string  `json:"name"`
	Email                string  `json:"email" transform:"lowercase"`
	Password             *string `json:"password"`
	IsActive             bool    `json:"is_active"`
	RoleIDs              []int64 `json:"role_ids"`
	PasswordConfirmation *string `json:"password_confirmation"`

	user *models.User
}

func (f *UserForm) Rules() validation.Rules {
	unique := model.Unique[models.User]()
	password := []validation.Rule{rule.Min(8), hash.Password, rule.Confirmed}
	if f.user == nil {
		password = append([]validation.Rule{rule.Required}, password...)
	} else {
		unique = unique.Ignore(f.user)
	}

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), unique),
		rule.Field(&f.Password, password...),
		rule.Field(&f.RoleIDs, rule.Max(20), rule.Each(rule.Distinct, model.Exists[models.Role]()).Label("role")).Label("roles"),
	)
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.User]().With("roles").Scope(models.WithoutTrashed)
	if filters.Trashed {
		query = model.Query[models.User]().With("roles").Scope(models.OnlyTrashed)
	}

	users, err := query.
		When(filters.Search != "", func(q *model.Builder[models.User]) *model.Builder[models.User] {
			return q.WhereGroup(func(q *model.Builder[models.User]) *model.Builder[models.User] {
				return q.WhereLike("name", "%"+filters.Search+"%", false).
					OrWhereLike("email", "%"+filters.Search+"%", false)
			})
		}).
		When(filters.Role != 0, func(q *model.Builder[models.User]) *model.Builder[models.User] {
			return q.WhereRelationEq("roles", "id", filters.Role)
		}).
		When(filters.Status != "", func(q *model.Builder[models.User]) *model.Builder[models.User] {
			return q.WhereEq("is_active", filters.Status == "active")
		}).
		OrderBy("name").
		OrderBy("id").
		Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	roles, err := model.Query[models.Role]().OrderBy("label").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	manageable := []int64{}
	for _, user := range users.Items() {
		allowed, err := auth.Can(r, models.ManageUser(&user))
		if err != nil {
			return web.Fail(err)
		}
		if allowed {
			manageable = append(manageable, user.ID)
		}
	}

	head.Merge(r, head.Head{Title: i18n.T(r, "Users")})

	return inertia.Render("users/Index", inertia.Props{
		"users":      users.WithQueryString().OnEachSide(1),
		"roles":      roles,
		"filters":    filters,
		"manageable": manageable,
	})
}

func Create(r *web.Request) *web.Response {
	roles, err := assignableRoles(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: i18n.T(r, "New user")})

	return inertia.Render("users/Create", inertia.Props{"roles": roles})
}

func Store(r *web.Request) *web.Response {
	var form UserForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}
	if res := guardRoles(r, form.RoleIDs, nil); res != nil {
		return res
	}

	hashed, err := hash.Make(r, *form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{Name: form.Name, Email: form.Email, Password: hashed, IsActive: &form.IsActive}
	if err := actions.CreateUser(r, &user, form.RoleIDs); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", i18n.T(r, "User created."))

	return web.RedirectRoute("users.index")
}

func Edit(r *web.Request) *web.Response {
	user, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Load(r, &user, "roles"); err != nil {
		return web.Fail(err)
	}
	roles, err := assignableRoles(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: i18n.T(r, "Edit :name", i18n.Args{"name": user.Name})})

	return inertia.Render("users/Edit", inertia.Props{"user": user, "roles": roles})
}

func Update(r *web.Request) *web.Response {
	user, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	form := UserForm{user: &user}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}
	if res := guardRoles(r, form.RoleIDs, &user); res != nil {
		return res
	}
	if res := guardSelf(r, &user, !form.IsActive, "is_active",
		i18n.T(r, "You cannot deactivate your own account."), i18n.T(r, "You cannot deactivate the last super admin.")); res != nil {
		return res
	}

	values := db.Values{"name": form.Name, "email": form.Email, "is_active": form.IsActive}
	if form.Password != nil && *form.Password != "" {
		hashed, err := hash.Make(r, *form.Password)
		if err != nil {
			return web.Fail(err)
		}
		values["password"] = hashed
	}

	if err := actions.UpdateUser(r, &user, values, form.RoleIDs); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", i18n.T(r, "User updated."))

	return web.RedirectRoute("users.index")
}

func Destroy(r *web.Request) *web.Response {
	user, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	if res := guardSelf(r, &user, true, "user",
		i18n.T(r, "You cannot delete your own account."), i18n.T(r, "You cannot delete the last super admin.")); res != nil {
		return res
	}

	if err := actions.SoftDelete(r, &user); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", i18n.T(r, "User moved to trash."))

	return web.Back()
}

func find(r *web.Request) (models.User, error) {
	user, err := model.Query[models.User]().Scope(models.WithoutTrashed).FromRoute(r, "user")
	if err != nil {
		return user, err
	}

	return user, auth.Authorize(r, models.ManageUser(&user))
}

// assignableRoles lists the roles the current user may give: every role for
// a super-admin, otherwise only roles whose permissions they hold too...
func assignableRoles(r *web.Request) ([]models.Role, error) {
	access, err := models.CurrentAccess(r)
	if err != nil {
		return nil, err
	}

	roles, err := model.Query[models.Role]().OrderBy("label").Get(r)
	if err != nil || access.IsSuperAdmin() {
		return roles, err
	}

	var assignable []models.Role
	for _, role := range roles {
		if role.Name == models.SuperAdminRole {
			continue
		}
		covered, err := coversRoles(r, []int64{role.ID})
		if err != nil {
			return nil, err
		}
		if covered {
			assignable = append(assignable, role)
		}
	}

	return assignable, nil
}

func coversRoles(r *web.Request, roleIDs []int64) (bool, error) {
	held, err := models.GrantedPermissions(r, models.CurrentUser(r).ID)
	if err != nil {
		return false, err
	}
	wanted, err := models.RolePermissions(r, roleIDs)
	if err != nil {
		return false, err
	}

	return models.Covers(held, wanted), nil
}

func guardRoles(r *web.Request, roleIDs []int64, user *models.User) *web.Response {
	access, err := models.CurrentAccess(r)
	if err != nil {
		return web.Fail(err)
	}
	if !access.IsSuperAdmin() {
		covered, err := coversRoles(r, roleIDs)
		if err != nil {
			return web.Fail(err)
		}
		if !covered {
			return web.Invalid("role_ids", i18n.T(r, "You can only give roles whose permissions you also have."))
		}
	}

	superAdmin, err := model.Query[models.Role]().WhereEq("name", models.SuperAdminRole).First(r)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return web.Fail(err)
	}

	granting := slices.Contains(roleIDs, superAdmin.ID)
	if granting && !access.IsSuperAdmin() {
		return web.Invalid("role_ids", i18n.T(r, "Only super admins can grant the super admin role."))
	}
	if user == nil || granting {
		return nil
	}

	last, err := actions.IsLastSuperAdmin(r, user)
	if err != nil {
		return web.Fail(err)
	}
	if last {
		return web.Invalid("role_ids", i18n.T(r, "The last super admin must keep the super admin role."))
	}

	return nil
}

// guardSelf takes its messages already translated, since each caller
// words the action its own way.
func guardSelf(r *web.Request, user *models.User, removing bool, field, ownMessage, lastMessage string) *web.Response {
	if !removing {
		return nil
	}
	if user.ID == models.CurrentUser(r).ID {
		return web.Invalid(field, ownMessage)
	}

	last, err := actions.IsLastSuperAdmin(r, user)
	if err != nil {
		return web.Fail(err)
	}
	if last {
		return web.Invalid(field, lastMessage)
	}

	return nil
}
