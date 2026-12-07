package middleware

import (
	"context"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/i18n"
	"app/services"
)

// The public site lives at / in the default language and under /<code> in
// every other active one. Unlike the panel, a public address ignores the
// visitor's cookie and browser, so it shows one language to everyone and
// search engines can index each.

var languagePrefix = regexp.MustCompile(`^/([a-z]{2,3})(/.*)?$`)

type publicLocaleKey struct{}

// LocalePrefix takes the language off the front of a public address before
// routing, so /en/about reaches the same route as /about, in English. The
// default language has no prefix: /id/about redirects to /about. A prefix
// that isn't an active language is left alone, to match a page or not.
type LocalePrefix struct {
	AdminPrefix string
}

func (m LocalePrefix) Handle(r *web.Request, next web.Next) *web.Response {
	match := languagePrefix.FindStringSubmatch(r.URL.Path)
	if match == nil {
		return next(r)
	}
	code, rest := match[1], cmpPath(match[2])
	if strings.HasPrefix(rest, m.AdminPrefix) {
		return next(r)
	}

	if err := actions.RefreshTranslations(r); err != nil {
		return web.Fail(err)
	}
	translator := services.From(r).Translator
	if !slices.Contains(translator.Codes(), code) {
		return next(r)
	}
	if code == translator.Default() {
		target := rest
		if r.URL.RawQuery != "" {
			target += "?" + r.URL.RawQuery
		}
		res := web.Redirect(target)
		res.Status = http.StatusMovedPermanently

		return res
	}

	r.URL.Path, r.URL.RawPath = rest, ""

	return next(r.WithContext(context.WithValue(r.Context(), publicLocaleKey{}, code)))
}

// publicLocale is the language a public address named, or the default.
func publicLocale(r *web.Request, translator *i18n.Translator) string {
	if code, ok := r.Context().Value(publicLocaleKey{}).(string); ok {
		return code
	}

	return translator.Default()
}

// Alternate is the current page in another language.
type Alternate struct {
	Code    string `json:"code"`
	Name    string `json:"name"`
	URL     string `json:"url"`
	Current bool   `json:"current"`
}

// PublicLocale shares, with a public page, the prefix its links take and
// the page's address in every language, for the language switcher. It also
// tells search engines about the page: its one address (canonical), the
// same page in each language (hreflang, with the default as x-default),
// and the site's description and logo for link previews.
type PublicLocale struct{}

func (PublicLocale) Handle(r *web.Request, next web.Next) *web.Response {
	translator := services.From(r).Translator
	locale := i18n.Locale(r, translator.Default())

	alternates := []Alternate{}
	links := []head.Link{}
	for _, language := range translator.Languages() {
		url := i18n.PublicPath(translator.Default(), language.Code, r.URL.Path)
		alternates = append(alternates, Alternate{Code: language.Code, Name: language.Name, Current: language.Code == locale, URL: url})
		links = append(links, head.Link{Rel: "alternate", Href: url, Hreflang: language.Code})
		if language.Code == translator.Default() {
			links = append(links, head.Link{Rel: "alternate", Href: url, Hreflang: "x-default"})
		}
	}

	site, err := actions.SiteIdentity(r)
	if err != nil {
		return web.Fail(err)
	}
	description, err := actions.SiteDescription(r)
	if err != nil {
		return web.Fail(err)
	}
	page := head.Head{
		Canonical:   head.CanonicalURL(i18n.PublicPath(translator.Default(), locale, r.URL.Path)),
		Description: description,
		Type:        "website",
		TwitterCard: "summary",
		Meta:        map[string]string{"og:locale": locale},
		Links:       links,
	}
	if site.Logo != "" {
		page.Images = []head.Image{{URL: site.Logo, Alt: site.Name}}
	}
	head.Merge(r, page)
	inertia.Share(r, "publicLocale", map[string]any{
		"prefix":     strings.TrimSuffix(i18n.PublicPath(translator.Default(), locale, "/"), "/"),
		"alternates": alternates,
	})

	return next(r)
}

func cmpPath(path string) string {
	if path == "" {
		return "/"
	}

	return path
}
