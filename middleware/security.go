package middleware

import (
	"crypto/rand"

	"go.laravel.com/vite"
	"go.laravel.com/web"
)

// SecurityHeaders adds what the framework's own SecurityHeaders leaves out.
// The policy allows only scripts that carry this response's nonce (and what
// they import), so markup slipped into a page can't run. Styles stay open:
// Vue and Inertia set them at runtime and they can't run code.
type SecurityHeaders struct {
	// HSTS is on only in production, where the site is served over HTTPS;
	// sending it from localhost would pin the browser to HTTPS there too.
	HSTS bool
}

func (m SecurityHeaders) Handle(r *web.Request, next web.Next) *web.Response {
	nonce := rand.Text()

	res := next(r.WithContext(vite.WithCSPNonce(r.Context(), nonce))).
		WithHeader("Content-Security-Policy",
			"script-src 'nonce-"+nonce+"' 'strict-dynamic'; object-src 'none'; base-uri 'none'; "+
				"frame-ancestors 'self'; form-action 'self'").
		WithHeader("Referrer-Policy", "strict-origin-when-cross-origin").
		WithHeader("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=(), usb=()")

	if m.HSTS {
		res = res.WithHeader("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
	}

	return res
}
