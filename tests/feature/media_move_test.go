package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/tests"
)

func TestFilesMoveToTheBucketAndBack(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	client.Seed("languages", "menus")
	admin := superAdmin(t, client)
	logo := libraryFile(t, client, &admin, pngFile(t, ""))
	client.ActingAs(&admin).Put("/administrator/site-settings/identity", url.Values{"logo_id": {id(logo)}})

	client.Command("media:move --to=s3").AssertFailed().AssertErrorOutputContains("no bucket is connected")

	server := fakeBucket(t)
	client.ActingAs(&admin).Put("/administrator/site-settings/storage", bucketForm(server.URL)).
		AssertRedirect("/administrator/site-settings/storage")

	client.Command("media:move --to=s3").AssertSuccessful().AssertErrorOutputContains("Moved 1 files.")
	moved, err := model.Find[models.Media](client.Context(), logo.ID)
	if err != nil {
		t.Fatal(err)
	}
	if moved.Disk != actions.BucketDisk {
		t.Fatalf("the file is on %q, want the bucket", moved.Disk)
	}
	client.Disk("public").AssertMissing(logo.Path)
	if saved := identity(t, client); saved.Logo.Disk != actions.BucketDisk {
		t.Errorf("the logo still points at %q", saved.Logo.Disk)
	}
	client.AssertDatabaseHas("audit_logs", db.Values{"auditable_type": "media", "event": "moved", "new_values->moved": 1})
	client.AssertDatabaseMissing("audit_logs", db.Values{"auditable_type": "media", "event": "updated"})

	client.Command("media:move --to=s3").AssertSuccessful().AssertErrorOutputContains("Every file is already there.")

	client.Command("media:move --to=local").AssertSuccessful()
	client.Disk("public").AssertExists(logo.Path)
	if saved := identity(t, client); saved.Logo.Disk != actions.LocalDisk {
		t.Errorf("the logo points at %q after moving back", saved.Logo.Disk)
	}

	client.Command("media:move --to=ftp").AssertFailed()
}
