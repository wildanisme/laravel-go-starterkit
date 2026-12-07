package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"

	"app/tests"
)

func TestPublicPagesDescribeThemselvesToSearchEngines(t *testing.T) {
	client := withLanguages(t)
	admin := superAdmin(t, client)
	client.ActingAs(&admin).Put("/administrator/site-settings/general", url.Values{
		"name": {"JDIH Kabupaten"}, "tagline": {"Hukum untuk semua"},
		"description": {"Dokumen hukum daerah."}, "description_translations[en]": {"Local legal documents."},
	})

	client.Get("/").AssertOK().
		AssertSee("<title data-inertia=\"title\">JDIH Kabupaten · Hukum untuk semua</title>").
		AssertSee(`<meta data-inertia="description" name="description" content="Dokumen hukum daerah.">`).
		AssertSee(`rel="canonical" href="http://example.com/"`).
		AssertSee(`rel="alternate" href="http://example.com/en" hreflang="en"`).
		AssertSee(`rel="alternate" href="http://example.com/" hreflang="x-default"`).
		AssertSee(`property="og:locale" content="id"`)

	client.Get("/en").AssertOK().
		AssertSee(`content="Local legal documents."`).
		AssertSee(`rel="canonical" href="http://example.com/en"`)
}

func TestRobotsKeepCrawlersOutOfThePanel(t *testing.T) {
	staging := tests.New(t)
	staging.Get("/robots.txt").AssertOK().AssertSee("Disallow: /\n")

	production := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "production", "APP_URL": "https://jdih.example.go.id"}))
	production.Get("https://jdih.example.go.id/robots.txt").AssertOK().
		AssertSee("Disallow: /administrator/").
		AssertSee("Sitemap: https://jdih.example.go.id/sitemap.xml")
}
