package actions

import (
	"context"
	"slices"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"

	"app/i18n"
	"app/models"
	"app/services"
	"app/settings"
)

// SocialLink is one of the site's accounts, as the public footer lists it.
type SocialLink struct {
	Network string `json:"network"`
	URL     string `json:"url"`
}

// PublicPage gives a public page what its layout shows on every page: the
// site's description, contact details, and social accounts.
func PublicPage(ctx context.Context, props inertia.Props) (inertia.Props, error) {
	general, err := Settings[settings.General](ctx)
	if err != nil {
		return nil, err
	}
	social, err := Settings[settings.Social](ctx)
	if err != nil {
		return nil, err
	}

	links := []SocialLink{}
	for _, network := range settings.Networks {
		if url := social.Links[network]; url != "" {
			links = append(links, SocialLink{network, url})
		}
	}
	slices.SortStableFunc(links, func(a, b SocialLink) int {
		return slices.Index(settings.Networks, a.Network) - slices.Index(settings.Networks, b.Network)
	})

	menu, err := PublicMenu(ctx)
	if err != nil {
		return nil, err
	}

	page := inertia.Props{
		"public.menu":        menu,
		"public.description": general.DescriptionTranslations.In(ctx, general.Description),
		"public.contact":     map[string]string{"email": general.Email, "phone": general.Phone, "address": general.Address},
		"public.social":      links,
	}
	for key, value := range props {
		page[key] = value
	}

	return page, nil
}

// SiteDescription is the site's description in ctx's language.
func SiteDescription(ctx context.Context) (string, error) {
	general, err := Settings[settings.General](ctx)
	if err != nil {
		return "", err
	}

	return general.DescriptionTranslations.In(ctx, general.Description), nil
}

// PublicLink is a public menu item ready to show: labelled in the page's
// language, and pointing at the page in that language.
type PublicLink struct {
	Label    string       `json:"label"`
	URL      string       `json:"url"`
	External bool         `json:"external"`
	Children []PublicLink `json:"children"`
}

// PublicMenu is the public site's navigation: active items, in order, with
// the items under each. An item under an inactive one is hidden with it.
func PublicMenu(ctx context.Context) ([]PublicLink, error) {
	items, err := model.Query[models.PublicMenuItem]().WhereEq("is_active", true).OrderBy("sort_order").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}

	translator := services.From(ctx).Translator
	locale := i18n.Locale(ctx, translator.Default())
	toLink := func(item models.PublicMenuItem) PublicLink {
		url := item.URL
		if !item.External() {
			url = i18n.PublicPath(translator.Default(), locale, url)
		}

		return PublicLink{Label: item.LabelTranslations.V.In(ctx, item.Label), URL: url, External: item.External(), Children: []PublicLink{}}
	}

	menu := []PublicLink{}
	position := map[int64]int{}
	for _, item := range items {
		if item.ParentID == nil {
			position[item.ID] = len(menu)
			menu = append(menu, toLink(item))
		}
	}
	for _, item := range items {
		if item.ParentID == nil {
			continue
		}
		if at, ok := position[*item.ParentID]; ok {
			menu[at].Children = append(menu[at].Children, toLink(item))
		}
	}

	return menu, nil
}

// SitemapPaths are the public pages search engines should know of, by
// their path in the default language: the front page and every page the
// public menu links to. Add a project's own pages, such as each published
// document, here.
func SitemapPaths(ctx context.Context) ([]string, error) {
	items, err := model.Query[models.PublicMenuItem]().WhereEq("is_active", true).OrderBy("sort_order").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}

	paths := []string{"/"}
	for _, item := range items {
		if item.External() {
			continue
		}
		path, _, _ := strings.Cut(item.URL, "?")
		path, _, _ = strings.Cut(path, "#")
		if !slices.Contains(paths, path) {
			paths = append(paths, path)
		}
	}

	return paths, nil
}
