package feature_test

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/models"
	"app/settings"
	"app/tests"
)

func pngFile(t *testing.T, field string) webtest.File {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}

	return webtest.File{Field: field, Name: "image.png", Content: buf.Bytes()}
}

func identity(t *testing.T, client *laraveltest.Client) settings.Identity {
	t.Helper()
	current, err := actions.Settings[settings.Identity](client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return current
}

// libraryFile uploads a file to the media library and returns it.
func libraryFile(t *testing.T, client *laraveltest.Client, admin *models.User, file webtest.File) models.Media {
	t.Helper()
	file.Field = "files[0]"
	client.ActingAs(admin).WithoutRedirects().Upload("/administrator/media", nil, file).AssertStatus(302)
	media, err := model.Query[models.Media]().OrderByDesc("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return media
}

func id(media models.Media) string { return fmt.Sprint(media.ID) }

func TestTheIdentityIsPickedFromTheMediaLibrary(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	client.Seed("languages", "menus")
	admin := superAdmin(t, client)
	logo := libraryFile(t, client, &admin, pngFile(t, ""))
	pdf := libraryFile(t, client, &admin, webtest.File{Name: "perda.pdf", Content: []byte("%PDF-1.4\n%%EOF")})

	client.ActingAs(&admin).Put("/administrator/site-settings/identity", url.Values{
		"logo_id": {id(logo)}, "favicon_id": {id(logo)}, "brand_color": {"#1d4ed8"},
	}).AssertRedirect("/administrator/site-settings/identity")

	saved := identity(t, client)
	if saved.Logo.MediaID != logo.ID || saved.Logo.Path != logo.Path || saved.Favicon.MediaID != logo.ID || !saved.LogoDark.Empty() {
		t.Fatalf("saved %+v", saved)
	}
	client.ActingAs(&admin).Get("/administrator/site-settings/identity").
		AssertProp("identity.logo.id", logo.ID).
		AssertProp("identity.logo_dark", nil).
		AssertProp("identity.brand_color", "#1d4ed8")

	// A file the site shows can't be deleted from under it.
	client.ActingAs(&admin).Delete("/administrator/media/" + id(logo)).AssertInvalid("media")

	client.ActingAs(&admin).Put("/administrator/site-settings/identity", url.Values{
		"logo_id": {id(pdf)}, "favicon_id": {id(pdf)}, "brand_color": {"blue"},
	}).AssertInvalid("logo_id", "favicon_id", "brand_color")

	client.ActingAs(&admin).Put("/administrator/site-settings/identity", url.Values{"brand_color": {""}})
	if saved := identity(t, client); !saved.Logo.Empty() || !saved.Favicon.Empty() {
		t.Errorf("the logo stays %+v after removing it", saved)
	}
	client.ActingAs(&admin).Delete("/administrator/media/" + id(logo))
	client.Disk("public").AssertMissing(logo.Path)

	viewer := userWithPermissions(t, client, "site-settings.view")
	client.ActingAs(&viewer).Put("/administrator/site-settings/identity", url.Values{"brand_color": {"#000000"}}).AssertForbidden()
}

func TestThePickerListsLibraryFiles(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	client.Seed("languages", "menus")
	admin := superAdmin(t, client)
	logo := libraryFile(t, client, &admin, pngFile(t, ""))
	libraryFile(t, client, &admin, webtest.File{Name: "perda.pdf", Content: []byte("%PDF-1.4\n%%EOF")})

	client.ActingAs(&admin).Get("/administrator/media-choices?type=image").AssertOK().
		AssertJSONPath("has_more", false).
		AssertJSONPath("data.0.id", float64(logo.ID)).
		AssertJSONMissingPath("data.1")

	stranger := userWithPermissions(t, client, "dashboard.view")
	client.ActingAs(&stranger).Get("/administrator/media-choices").AssertForbidden()
}
