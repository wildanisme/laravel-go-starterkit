package feature_test

import (
	"bytes"
	"image"
	"image/png"
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/actions"
	"app/settings"
	"app/tests"
)

func pngFile(t *testing.T, field string) webtest.File {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}

	return webtest.File{Field: field, Name: field + ".png", Content: buf.Bytes()}
}

func identity(t *testing.T, client *laraveltest.Client) settings.Identity {
	t.Helper()
	current, err := actions.Settings[settings.Identity](client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return current
}

func TestTheIdentityKeepsLogosAndTheBrandColour(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	client.Seed("languages")
	admin := superAdmin(t, client)

	client.ActingAs(&admin).Upload("/administrator/site-settings/identity", url.Values{"brand_color": {"#1d4ed8"}},
		pngFile(t, "logo"), pngFile(t, "favicon")).
		AssertRedirect("/administrator/site-settings/identity")

	saved := identity(t, client)
	if saved.BrandColor != "#1d4ed8" || saved.Logo.Disk != actions.LocalDisk || saved.Favicon.Empty() || !saved.LogoDark.Empty() {
		t.Fatalf("saved %+v", saved)
	}
	client.Disk("public").AssertExists(saved.Logo.Path)
	client.ActingAs(&admin).Get("/administrator/site-settings/identity").AssertProp("identity.brand_color", "#1d4ed8")

	// A new logo replaces the old file; removing the favicon deletes it.
	client.ActingAs(&admin).Upload("/administrator/site-settings/identity", url.Values{"brand_color": {"#1d4ed8"}, "remove_favicon": {"true"}},
		pngFile(t, "logo")).
		AssertRedirect("/administrator/site-settings/identity")
	next := identity(t, client)
	client.Disk("public").AssertMissing(saved.Logo.Path)
	client.Disk("public").AssertMissing(saved.Favicon.Path)
	client.Disk("public").AssertExists(next.Logo.Path)
	if !next.Favicon.Empty() {
		t.Errorf("the favicon is still %+v", next.Favicon)
	}
}

func TestTheIdentityTakesOnlyImages(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	client.Seed("languages")
	admin := superAdmin(t, client)

	client.ActingAs(&admin).Upload("/administrator/site-settings/identity", url.Values{"brand_color": {"blue"}},
		webtest.File{Field: "logo", Name: "logo.svg", Content: []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`)}).
		AssertInvalid("logo", "brand_color")

	viewer := userWithPermissions(t, client, "site-settings.view")
	client.ActingAs(&viewer).Upload("/administrator/site-settings/identity", url.Values{"brand_color": {"#000000"}}).AssertForbidden()
}
