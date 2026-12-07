// Package sitemap lists the public site's pages for search engines.
package sitemap

import (
	"encoding/xml"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/web"

	"app/actions"
	"app/i18n"
	"app/services"
)

type urlset struct {
	XMLName xml.Name `xml:"urlset"`
	XMLNS   string   `xml:"xmlns,attr"`
	XHTML   string   `xml:"xmlns:xhtml,attr"`
	URLs    []entry  `xml:"url"`
}

type entry struct {
	Loc        string      `xml:"loc"`
	Alternates []alternate `xml:"xhtml:link"`
}

type alternate struct {
	Rel      string `xml:"rel,attr"`
	Hreflang string `xml:"hreflang,attr"`
	Href     string `xml:"href,attr"`
}

// Show lists every public page in every active language, each naming its
// copies in the others, as search engines expect of a multilingual site.
func Show(r *web.Request) *web.Response {
	paths, err := actions.SitemapPaths(r)
	if err != nil {
		return web.Fail(err)
	}

	translator := services.From(r).Translator
	base := strings.TrimSuffix(config.From(r).App.URL, "/")
	address := func(code, path string) string { return base + i18n.PublicPath(translator.Default(), code, path) }

	set := urlset{XMLNS: "http://www.sitemaps.org/schemas/sitemap/0.9", XHTML: "http://www.w3.org/1999/xhtml"}
	for _, path := range paths {
		alternates := []alternate{}
		for _, language := range translator.Languages() {
			alternates = append(alternates, alternate{"alternate", language.Code, address(language.Code, path)})
		}
		alternates = append(alternates, alternate{"alternate", "x-default", address(translator.Default(), path)})
		for _, language := range translator.Languages() {
			set.URLs = append(set.URLs, entry{Loc: address(language.Code, path), Alternates: alternates})
		}
	}

	body, err := xml.MarshalIndent(set, "", "  ")
	if err != nil {
		return web.Fail(err)
	}
	res := web.Text(xml.Header + string(body) + "\n")
	res.Header.Set("Content-Type", "application/xml; charset=utf-8")

	return res
}
