package audit

import "context"

type requestKey struct{}

type request struct {
	ip        string
	userAgent string
}

func requestFrom(ctx context.Context) (request, bool) {
	req, ok := ctx.Value(requestKey{}).(request)

	return req, ok
}
