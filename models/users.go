package models

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

// Users keeps trashed accounts out of authentication, and signs inactive
// accounts out on their next request. Inactive accounts can still be found
// for login, so the login form can explain why it refuses them...
type Users struct {
	auth.ModelUsers[User]
}

func (Users) Find(ctx context.Context, id string) (*User, error) {
	user, err := model.Query[User]().Scope(WithoutTrashed).WhereEq("is_active", true).Find(ctx, id)

	return auth.Found(&user, err)
}

func (Users) FindForLogin(ctx context.Context, email string) (*User, error) {
	user, err := model.Query[User]().Scope(WithoutTrashed).WhereEq("email", email).First(ctx)

	return auth.Found(&user, err)
}
