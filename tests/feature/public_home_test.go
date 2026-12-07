package feature_test

import (
	"net/url"
	"testing"
)

func TestTheHomePageShowsTheSite(t *testing.T) {
	client := withLanguages(t)
	admin := superAdmin(t, client)
	client.ActingAs(&admin).Put("/administrator/site-settings/general", url.Values{
		"name": {"JDIH Kabupaten"}, "description": {"Dokumen hukum daerah."}, "email": {"jdih@example.go.id"},
	})
	client.ActingAs(&admin).Put("/administrator/site-settings/social", url.Values{
		"youtube": {"https://youtube.com/@jdih"}, "facebook": {"https://facebook.com/jdih"},
	})

	client.Get("/").AssertOK().
		AssertInertia("public/Home").
		AssertProp("site.name", "JDIH Kabupaten").
		AssertProp("public.description", "Dokumen hukum daerah.").
		AssertProp("public.contact.email", "jdih@example.go.id").
		AssertProp("public.social.0.network", "facebook").
		AssertProp("public.social.1.network", "youtube")
}

func TestEachLanguageHasItsOwnAddress(t *testing.T) {
	client := withLanguages(t)

	client.WithCookie("locale", "en").Get("/").AssertOK().
		AssertProp("locale", "id").
		AssertProp("publicLocale.prefix", "").
		AssertProp("publicLocale.alternates.1.url", "/en")
	client.Get("/en").AssertOK().
		AssertInertia("public/Home").
		AssertProp("locale", "en").
		AssertProp("publicLocale.prefix", "/en").
		AssertProp("publicLocale.alternates.0.url", "/").
		AssertProp("publicLocale.alternates.1.current", true)

	client.WithoutRedirects().Get("/id").AssertStatus(301).AssertHeader("Location", "/")
	client.Get("/fr").AssertNotFound().AssertInertia("public/NotFound")
	client.Get("/up").AssertOK()
	client.Get("/favicon.ico").AssertOK()
}
