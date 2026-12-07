package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/models"
	"app/tests"
)

func TestMediaRecordsWhoUploadedIt(t *testing.T) {
	client := withLanguages(t)
	admin := superAdmin(t, client)

	media := models.Media{Disk: "public", Path: "media/a.png", Name: "a.png", MimeType: "image/png", Size: 10}
	if err := model.Create(client.ActingAs(&admin).Context(), &media); err != nil {
		t.Fatal(err)
	}
	loaded, err := model.Query[models.Media]().With("creator").Find(client.Context(), media.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Creator == nil || loaded.Creator.ID != admin.ID || !loaded.IsImage() {
		t.Errorf("loaded %+v", loaded)
	}
}

func TestManyFilesAreUploadedAtOnce(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	client.Seed("languages", "menus")
	admin := superAdmin(t, client)

	client.ActingAs(&admin).WithoutRedirects().From("/administrator/media").
		Upload("/administrator/media", nil,
			pngFile(t, "files[0]"),
			webtest.File{Field: "files[1]", Name: "perda.pdf", Content: []byte("%PDF-1.4\n%âãÏÓ\n1 0 obj<<>>endobj\ntrailer<<>>\n%%EOF")}).
		AssertRedirect("/administrator/media")

	files, err := model.Query[models.Media]().OrderBy("id").Get(client.Context())
	if err != nil || len(files) != 2 {
		t.Fatalf("stored %d files (%v)", len(files), err)
	}
	if files[0].Width == nil || *files[0].Width != 4 || files[1].MimeType != "application/pdf" || files[1].Width != nil {
		t.Errorf("recorded %+v and %+v", files[0], files[1])
	}
	client.Disk("public").AssertExists(files[0].Path)

	client.ActingAs(&admin).Upload("/administrator/media", nil,
		webtest.File{Field: "files[0]", Name: "x.svg", Content: []byte(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`)}).
		AssertInvalid("files.0")

	viewer := userWithPermissions(t, client, "media.view")
	client.ActingAs(&viewer).Upload("/administrator/media", nil, pngFile(t, "files[0]")).AssertForbidden()
}

func TestWebpSizesAreRead(t *testing.T) {
	// A 1x1 lossless WebP.
	webp := []byte{0x52, 0x49, 0x46, 0x46, 0x1a, 0, 0, 0, 0x57, 0x45, 0x42, 0x50, 0x56, 0x50, 0x38, 0x4c, 0x0d, 0, 0, 0, 0x2f, 0, 0, 0, 0x10, 0x07, 0x10, 0x11, 0x11, 0x88, 0x88, 0xfe, 0x07, 0}
	client := tests.New(t, laraveltest.FakeDisk("public"))
	client.Seed("languages", "menus")
	admin := superAdmin(t, client)

	client.ActingAs(&admin).Upload("/administrator/media", nil, webtest.File{Field: "files[0]", Name: "dot.webp", Content: webp})
	media, err := model.Query[models.Media]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if media.Width == nil || *media.Width != 1 || *media.Height != 1 {
		t.Errorf("read %v x %v", media.Width, media.Height)
	}
}

func TestTheLibraryIsBrowsedDescribedAndPruned(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	client.Seed("languages", "menus")
	admin := superAdmin(t, client)

	client.ActingAs(&admin).From("/administrator/media").
		Upload("/administrator/media", nil, pngFile(t, "files[0]"),
			webtest.File{Field: "files[1]", Name: "perda.pdf", Content: []byte("%PDF-1.4\n%%EOF")}).
		AssertFlash("toast", "2 file diunggah.")

	client.ActingAs(&admin).Get("/administrator/media").AssertOK().
		AssertInertia("media/Index").
		AssertProp("media.total", 2).
		AssertProp("media.data.0.name", "perda.pdf")
	client.ActingAs(&admin).Get("/administrator/media?type=image").AssertProp("media.total", 1)
	client.ActingAs(&admin).Get("/administrator/media?type=document&search=PERDA").AssertProp("media.total", 1)

	image, err := model.Query[models.Media]().WhereLike("mime_type", "image/%", true).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&admin).Get("/administrator/media?type=image").AssertProp("media.data.0.url", "http://example.com/storage/"+image.Path)

	path := fmt.Sprint("/administrator/media/", image.ID)
	client.ActingAs(&admin).From("/administrator/media").Put(path, url.Values{
		"alt": {"Logo kabupaten"}, "alt_translations[en]": {"The regency's crest"},
	}).AssertRedirect("/administrator/media")
	client.AssertDatabaseHas("media", db.Values{"id": image.ID, "alt": "Logo kabupaten", "alt_translations->en": "The regency's crest"})

	client.ActingAs(&admin).From("/administrator/media").Delete(path).AssertRedirect("/administrator/media")
	client.AssertDatabaseMissing("media", db.Values{"id": image.ID})
	client.Disk("public").AssertMissing(image.Path)

	viewer := userWithPermissions(t, client, "media.view")
	client.ActingAs(&viewer).Get("/administrator/media").AssertOK()
	client.ActingAs(&viewer).Delete("/administrator/media/1").AssertForbidden()
}

func TestFilesInAPrivateBucketAreReachedThroughExpiringLinks(t *testing.T) {
	client := withLanguages(t)
	client.Seed("menus")
	admin := superAdmin(t, client)
	server := fakeBucket(t)

	form := bucketForm(server.URL)
	form.Set("private", "true")
	client.ActingAs(&admin).Put("/administrator/site-settings/storage", form).AssertRedirect("/administrator/site-settings/storage")
	client.ActingAs(&admin).WithoutRedirects().Upload("/administrator/media", nil, pngFile(t, "files[0]"))

	media, err := model.Query[models.Media]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if media.Disk != "s3" {
		t.Fatalf("stored on %q, want the bucket", media.Disk)
	}

	page := client.ActingAs(&admin).Get("/administrator/media").AssertOK()
	page.AssertSee("X-Amz-Signature")
	page.AssertProp("media.data.0.link", strings.TrimSuffix(config.From(client.Context()).App.URL, "/")+media.LinkPath())

	res := client.WithoutRedirects().Get(media.LinkPath())
	res.AssertStatus(302).AssertHeader("Cache-Control", "no-cache")
	if location := res.Header.Get("Location"); !strings.HasPrefix(location, server.URL) || !strings.Contains(location, "X-Amz-Signature") {
		t.Errorf("the link goes to %q, want a signed link into the bucket", location)
	}
}

func TestFilesOnTheServerAreLinkedDirectly(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	client.Seed("languages", "menus")
	admin := superAdmin(t, client)
	client.ActingAs(&admin).WithoutRedirects().Upload("/administrator/media", nil, pngFile(t, "files[0]"))

	media, err := model.Query[models.Media]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.WithoutRedirects().Get(media.LinkPath()).AssertStatus(302).AssertHeader("Location", "http://example.com/storage/"+media.Path)
	client.WithoutRedirects().Get("/files/999/missing.png").AssertNotFound()
}
