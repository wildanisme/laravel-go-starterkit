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
