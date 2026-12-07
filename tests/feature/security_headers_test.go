package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/tests"
)

func TestPagesOnlyRunScriptsCarryingTheirNonce(t *testing.T) {
	client := tests.New(t)

	client.Get("/administrator/login").
		AssertOK().
		AssertHeaderContains("Content-Security-Policy", "'strict-dynamic'").
		AssertHeaderContains("Content-Security-Policy", "object-src 'none'").
		AssertHeaderContains("Content-Security-Policy", "frame-ancestors 'self'").
		AssertHeader("Referrer-Policy", "strict-origin-when-cross-origin").
		AssertHeaderPresent("Permissions-Policy").
		AssertSee(`<script nonce="`).
		AssertDontSee("fonts.googleapis.com")
}

func TestHSTSIsSentOnlyInProduction(t *testing.T) {
	tests.New(t).Get("/administrator/login").AssertHeaderMissing("Strict-Transport-Security")

	production := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "production", "APP_URL": "http://example.com"}))
	production.Get("/administrator/login").AssertOK().AssertHeaderContains("Strict-Transport-Security", "max-age=31536000")
}

func TestErrorPagesCarryThePolicyToo(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "production", "APP_URL": "https://admin.test"}))

	client.Get("/administrator/login").AssertStatus(400).AssertHeaderPresent("Content-Security-Policy")
}

func TestTheVisitorsAddressComesOnlyThroughATrustedProxy(t *testing.T) {
	forwarded := func(client *laraveltest.Client) {
		client.WithHeader("X-Forwarded-For", "203.0.113.9").
			Post("/administrator/login", url.Values{"email": {"nobody@example.com"}, "password": {"guess"}}).
			AssertInvalid("email")
	}

	trusting := tests.New(t, laraveltest.Env(map[string]string{"TRUSTED_PROXIES": "0.0.0.0/0,::/0"}))
	forwarded(trusting)
	trusting.AssertDatabaseHas("audit_logs", db.Values{"event": "login-failed", "ip_address": "203.0.113.9"})

	untrusting := tests.New(t)
	forwarded(untrusting)
	untrusting.AssertDatabaseMissing("audit_logs", db.Values{"ip_address": "203.0.113.9"})
}
