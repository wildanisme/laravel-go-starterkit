package audit

import (
	"context"

	"go.laravel.com/web"
)

type requestKey struct{}

type request struct {
	ip        string
	userAgent string
}

// Capture keeps the client's IP address and user agent in the request's
// context, so audit entries written by listeners can include them.
type Capture struct{}

func (Capture) Handle(r *web.Request, next web.Next) *web.Response {
	req := request{ip: r.IP(), userAgent: r.UserAgent()}

	return next(r.WithContext(context.WithValue(r, requestKey{}, req)))
}

func requestFrom(ctx context.Context) (request, bool) {
	req, ok := ctx.Value(requestKey{}).(request)

	return req, ok
}
