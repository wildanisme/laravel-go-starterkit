package feature_test

import (
	"testing"

	"go.laravel.com/model"

	"app/models"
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
