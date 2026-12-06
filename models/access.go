package models

import (
	"context"
	"fmt"
	"slices"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/db"
)

// Access is what a user may do: their role names and the permissions those
// roles grant through active, untrashed menus.
type Access struct {
	Roles       []string `json:"roles"`
	Permissions []string `json:"permissions"`
}

// AccessFor loads a user's access once per request...
var AccessFor = laravel.OnceFor(LoadAccess)

func CurrentAccess(ctx context.Context) (Access, error) {
	user := CurrentUser(ctx)
	if user == nil {
		return Access{}, nil
	}

	return AccessFor(ctx, user.ID)
}

func (a Access) IsSuperAdmin() bool {
	return slices.Contains(a.Roles, SuperAdminRole)
}

func (a Access) Can(permission string) bool {
	return a.IsSuperAdmin() || slices.Contains(a.Permissions, permission)
}

func LoadAccess(ctx context.Context, userID int64) (Access, error) {
	roles, err := db.Table("roles").
		Join("role_user", "role_user.role_id", "=", "roles.id").
		WhereEq("role_user.user_id", userID).
		OrderBy("roles.name").
		Pluck[string](ctx, "roles.name")
	if err != nil {
		return Access{}, fmt.Errorf("load roles: %w", err)
	}

	permissions, err := db.Table("permissions").
		Join("permission_role", "permission_role.permission_id", "=", "permissions.id").
		Join("role_user", "role_user.role_id", "=", "permission_role.role_id").
		Join("menus", "menus.id", "=", "permissions.menu_id").
		LeftJoin("menus as parents", "parents.id", "=", "menus.parent_id").
		WhereEq("role_user.user_id", userID).
		WhereEq("menus.is_active", true).
		WhereNull("menus.deleted_at").
		WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereNull("parents.id").OrWhereGroup(func(q *db.Query) *db.Query {
				return q.WhereEq("parents.is_active", true).WhereNull("parents.deleted_at")
			})
		}).
		Distinct().
		OrderBy("permissions.name").
		Pluck[string](ctx, "permissions.name")
	if err != nil {
		return Access{}, fmt.Errorf("load permissions: %w", err)
	}

	return Access{Roles: roles, Permissions: permissions}, nil
}

func HasPermission(name string) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		access, err := AccessFor(ctx, user.ID)
		if err != nil {
			return err
		}

		return auth.Allow(access.Can(name))
	}
}
