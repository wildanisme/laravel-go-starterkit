package middleware

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
)

// Can lets a request through only when the signed-in user holds the named
// permission. Put it behind auth.Authenticate so guests go to the login page.
type Can string

func (permission Can) Handle(r *web.Request, next web.Next) *web.Response {
	if err := auth.Authorize(r, models.HasPermission(string(permission))); err != nil {
		return web.Fail(err)
	}

	return next(r)
}
