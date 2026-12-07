package middleware

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

// ClientRendered keeps the panel out of server-side rendering, which only
// the public site needs, for visitors and search engines seeing the page
// before its script runs. The panel reads browser state, such as the
// sidebar's width, as it renders, and no crawler is let in.
type ClientRendered struct{}

func (ClientRendered) Handle(r *web.Request, next web.Next) *web.Response {
	inertia.WithoutSSR(r)

	return next(r)
}
