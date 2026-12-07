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

func TestTheSitemapListsEveryPageInEveryLanguage(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_URL": "https://jdih.example.go.id"}))
	client.Seed("languages", "menus")
	admin := superAdmin(t, client)
	client.ActingAs(&admin).Post("https://jdih.example.go.id/administrator/public-menu", url.Values{"label": {"Tentang"}, "url": {"/about#team"}, "is_active": {"true"}})
	client.ActingAs(&admin).Post("https://jdih.example.go.id/administrator/public-menu", url.Values{"label": {"Luar"}, "url": {"https://example.org"}, "is_active": {"true"}})

	client.Get("https://jdih.example.go.id/sitemap.xml").AssertOK().
		AssertHeader("Content-Type", "application/xml; charset=utf-8").
		AssertSee("<loc>https://jdih.example.go.id/</loc>").
		AssertSee("<loc>https://jdih.example.go.id/en/about</loc>").
		AssertSee(`<xhtml:link rel="alternate" hreflang="en" href="https://jdih.example.go.id/en/about"></xhtml:link>`).
		AssertSee(`hreflang="x-default" href="https://jdih.example.go.id/about"`).
		AssertDontSee("example.org")
}
