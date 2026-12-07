package feature_test

import (
	"net/url"
	"testing"

	"app/actions"
	"app/settings"
)

func TestTheSocialSectionKeepsOnlyTheNetworksInUse(t *testing.T) {
	client := withLanguages(t)
	admin := superAdmin(t, client)

	client.ActingAs(&admin).Put("/administrator/site-settings/social", url.Values{
		"instagram": {"https://instagram.com/jdih"}, "x": {""}, "whatsapp": {"https://wa.me/6281234"},
	}).AssertRedirect("/administrator/site-settings/social")

	social, err := actions.Settings[settings.Social](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(social.Links) != 2 || social.Links["instagram"] != "https://instagram.com/jdih" {
		t.Errorf("saved %+v", social.Links)
	}
	client.ActingAs(&admin).Get("/administrator/site-settings/social").AssertProp("links.whatsapp", "https://wa.me/6281234")

	client.ActingAs(&admin).Put("/administrator/site-settings/social", url.Values{
		"facebook": {"javascript:alert(1)"}, "youtube": {"http://youtube.com/x"},
	}).AssertInvalid("facebook", "youtube")
}
