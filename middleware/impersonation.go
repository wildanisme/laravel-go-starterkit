package middleware

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/i18n"
	"app/models"
)

// NotImpersonating keeps account-owner actions, like changing the password
// or deleting the account, out of a super-admin's reach while they are
// signed in as someone else.
type NotImpersonating struct{}

func (NotImpersonating) Handle(r *web.Request, next web.Next) *web.Response {
	if _, ok := models.Impersonator(r); ok {
		return web.Fail(auth.Deny(i18n.T(r, "Only the account owner can do this. Stop impersonating first.")))
	}

	return next(r)
}
