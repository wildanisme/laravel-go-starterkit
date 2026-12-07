// Package storagesettings points uploads at an S3-compatible bucket, or
// back at the server's own disk.
package storagesettings

import (
	"go.laravel.com/crypt"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/i18n"
	"app/settings"
)

type StorageForm struct {
	Endpoint  string `json:"endpoint"`
	Region    string `json:"region"`
	Bucket    string `json:"bucket"`
	AccessKey string `json:"access_key"`
	// SecretKey left blank keeps the one already saved.
	SecretKey string `json:"secret_key"`
	PathStyle bool   `json:"path_style"`
	URL       string `json:"url"`
	Private   bool   `json:"private"`

	hasSecret bool
}

func (f *StorageForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Endpoint, rule.URL, rule.Max(255)),
		rule.Field(&f.Region, rule.Max(50)),
		rule.Field(&f.Bucket, rule.Required, rule.Max(63)),
		rule.Field(&f.AccessKey, rule.Required, rule.Max(255)).Label("access key"),
		rule.Field(&f.SecretKey, rule.When(!f.hasSecret, rule.Required), rule.Max(255)).Label("secret key"),
		rule.Field(&f.URL, rule.URL, rule.Max(255)).Label("public URL"),
	)
}

// view is what the browser may see of the storage settings: everything
// but the secret key, of which it learns only whether one is saved.
type view struct {
	Enabled   bool   `json:"enabled"`
	Endpoint  string `json:"endpoint"`
	Region    string `json:"region"`
	Bucket    string `json:"bucket"`
	AccessKey string `json:"access_key"`
	HasSecret bool   `json:"has_secret"`
	PathStyle bool   `json:"path_style"`
	URL       string `json:"url"`
	Private   bool   `json:"private"`
}

func Edit(r *web.Request) *web.Response {
	current, err := actions.Settings[settings.Storage](r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: i18n.T(r, "Site settings")})

	return inertia.Render("site-settings/Storage", inertia.Props{"storage": view{
		Enabled: current.Enabled, Endpoint: current.Endpoint, Region: current.Region, Bucket: current.Bucket,
		AccessKey: current.AccessKey, HasSecret: current.SecretKey != "", PathStyle: current.PathStyle,
		URL: current.URL, Private: current.Private,
	}})
}

// Update saves the bucket only once it has been reached with these keys,
// so a typo never sends uploads somewhere they fail.
func Update(r *web.Request) *web.Response {
	current, err := actions.Settings[settings.Storage](r)
	if err != nil {
		return web.Fail(err)
	}

	form := StorageForm{hasSecret: current.SecretKey != ""}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	secret := current.SecretKey
	if form.SecretKey != "" {
		if secret, err = crypt.EncryptString(r, form.SecretKey); err != nil {
			return web.Fail(err)
		}
	}
	next := settings.Storage{
		Enabled: true, Endpoint: form.Endpoint, Region: form.Region, Bucket: form.Bucket,
		AccessKey: form.AccessKey, SecretKey: secret, PathStyle: form.PathStyle, URL: form.URL, Private: form.Private,
	}

	disk, err := actions.BuildBucket(r, next)
	if err == nil {
		err = actions.CheckBucket(r, disk)
	}
	if err != nil {
		return web.Invalid("bucket", i18n.T(r, "Couldn't use the bucket with these settings: :error", i18n.Args{"error": err.Error()}))
	}

	if err := actions.SaveSettings(r, next); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", i18n.T(r, "Connected. New uploads go to the bucket."))

	return web.RedirectRoute("site-settings.storage.edit")
}

// Destroy forgets the bucket and its keys; new uploads go to the server's
// own disk again. Files already in the bucket stay there.
func Destroy(r *web.Request) *web.Response {
	if err := actions.SaveSettings(r, settings.Storage{}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", i18n.T(r, "New uploads go to this server again."))

	return web.RedirectRoute("site-settings.storage.edit")
}
