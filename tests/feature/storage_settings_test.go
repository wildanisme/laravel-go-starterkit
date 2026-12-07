package feature_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"

	"go.laravel.com/db"

	"app/actions"
	"app/settings"
)

// fakeBucket is just enough of an S3-compatible service for the
// connection check: path-style PUT, GET, and DELETE of objects.
func fakeBucket(t *testing.T) *httptest.Server {
	t.Helper()

	var mu sync.Mutex
	objects := map[string][]byte{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch r.Method {
		case http.MethodPut:
			body, _ := io.ReadAll(r.Body)
			objects[r.URL.Path] = body
		case http.MethodGet, http.MethodHead:
			body, ok := objects[r.URL.Path]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			_, _ = w.Write(body)
		case http.MethodDelete:
			delete(objects, r.URL.Path)
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	t.Cleanup(server.Close)

	return server
}

func bucketForm(endpoint string) url.Values {
	return url.Values{
		"endpoint": {endpoint}, "region": {"us-east-1"}, "bucket": {"media"},
		"access_key": {"AKIATEST"}, "secret_key": {"secret-value"}, "path_style": {"true"},
	}
}

func TestABucketIsUsedOnlyOnceItCanBeReached(t *testing.T) {
	client := withLanguages(t)
	admin := superAdmin(t, client)
	ctx := client.Context()

	client.ActingAs(&admin).Put("/administrator/site-settings/storage", bucketForm("http://127.0.0.1:1")).
		AssertInvalid("bucket")
	if _, name, _ := actions.MediaDisk(ctx); name != actions.LocalDisk {
		t.Errorf("uploads go to %q after a failed check, want the local disk", name)
	}

	server := fakeBucket(t)
	client.ActingAs(&admin).Put("/administrator/site-settings/storage", bucketForm(server.URL)).
		AssertRedirect("/administrator/site-settings/storage")

	disk, name, err := actions.MediaDisk(ctx)
	if err != nil || name != actions.BucketDisk {
		t.Fatalf("uploads go to %q (%v), want the bucket", name, err)
	}
	if err := disk.Put(ctx, "hello.txt", []byte("hi")); err != nil {
		t.Errorf("the bucket disk can't write: %v", err)
	}
}

func TestTheSecretKeyNeverLeavesTheServer(t *testing.T) {
	client := withLanguages(t)
	admin := superAdmin(t, client)
	server := fakeBucket(t)

	client.ActingAs(&admin).Put("/administrator/site-settings/storage", bucketForm(server.URL)).
		AssertRedirect("/administrator/site-settings/storage")

	saved, err := actions.Settings[settings.Storage](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if saved.SecretKey == "" || strings.Contains(saved.SecretKey, "secret-value") {
		t.Errorf("the secret key is stored as %q, want it encrypted", saved.SecretKey)
	}

	client.ActingAs(&admin).Get("/administrator/site-settings/storage").
		AssertProp("storage.has_secret", true).
		AssertPropMissing("storage.secret_key").
		AssertDontSee("secret-value")

	client.AssertDatabaseHas("audit_logs", db.Values{"auditable_type": "settings.storage", "new_values->secret_key": "[hidden]"})

	// Saving again without a secret keeps the one already stored.
	form := bucketForm(server.URL)
	form.Set("secret_key", "")
	form.Set("bucket", "media")
	client.ActingAs(&admin).Put("/administrator/site-settings/storage", form).AssertRedirect("/administrator/site-settings/storage")
}

func TestUploadsGoBackToTheServerWhenTheBucketIsDropped(t *testing.T) {
	client := withLanguages(t)
	admin := superAdmin(t, client)
	server := fakeBucket(t)

	client.ActingAs(&admin).Put("/administrator/site-settings/storage", bucketForm(server.URL))
	client.ActingAs(&admin).Delete("/administrator/site-settings/storage").AssertRedirect("/administrator/site-settings/storage")

	if _, name, _ := actions.MediaDisk(client.Context()); name != actions.LocalDisk {
		t.Errorf("uploads go to %q, want the local disk", name)
	}
	client.ActingAs(&admin).Get("/administrator/site-settings/storage").AssertProp("storage.enabled", false)
}
