package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/mails"
	"app/tests"
)

func TestThePanelGoesByTheSitesName(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	client.Seed("languages")
	admin := superAdmin(t, client)

	client.ActingAs(&admin).Put("/administrator/site-settings/general", url.Values{
		"name": {"JDIH Kabupaten"}, "name_translations[en]": {"Regency Legal Archive"},
	})
	client.Seed("menus")
	favicon := libraryFile(t, client, &admin, pngFile(t, ""))
	client.ActingAs(&admin).Put("/administrator/site-settings/identity", url.Values{"favicon_id": {id(favicon)}, "brand_color": {"#1d4ed8"}})

	client.Get("/administrator/login").
		AssertProp("site.name", "JDIH Kabupaten").
		AssertProp("site.brand_color", "#1d4ed8").
		AssertSee("Masuk · JDIH Kabupaten").
		AssertSee(`rel="icon"`).
		AssertProp("site.theme.light.accent", "#1d4ed8").
		AssertSee(`content="#1d4ed8" media="(prefers-color-scheme: light)"`)

	client.WithCookie("locale", "en").Get("/administrator/login").AssertSee("Log in · Regency Legal Archive")
}

func TestEmailsGoByTheSitesName(t *testing.T) {
	client := withLanguages(t)
	admin := superAdmin(t, client)
	client.ActingAs(&admin).Put("/administrator/site-settings/general", url.Values{"name": {"JDIH Kabupaten"}})

	emails := mailtest.New(client)
	user := client.Create(factories.User)
	message, err := mails.NewResetPassword(client.Context(), &user, "https://example.com/reset")
	if err != nil {
		t.Fatal(err)
	}
	if err := mail.To(&user).Send(client.Context(), message); err != nil {
		t.Fatal(err)
	}

	html := emails.Sent[mails.ResetPassword]()[0].HTML
	for _, want := range []string{"<title>JDIH Kabupaten</title>", "akun JDIH Kabupaten", "© JDIH Kabupaten"} {
		if !strings.Contains(html, want) {
			t.Errorf("email lacks %q", want)
		}
	}
}
