package actions

import (
	"cmp"
	"context"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/head"

	"app/settings"
)

// Site is how the site presents itself, ready for pages and emails.
type Site struct {
	Name       string `json:"name"`
	Tagline    string `json:"tagline"`
	Logo       string `json:"logo"`
	LogoDark   string `json:"logo_dark"`
	Favicon    string `json:"favicon"`
	BrandColor string `json:"brand_color"`
}

// SiteIdentity reads the General and Identity settings in ctx's language.
// Until the site is named, it goes by the application's name.
func SiteIdentity(ctx context.Context) (Site, error) {
	general, err := Settings[settings.General](ctx)
	if err != nil {
		return Site{}, err
	}
	identity, err := Settings[settings.Identity](ctx)
	if err != nil {
		return Site{}, err
	}

	site := Site{
		Name:       cmp.Or(general.NameTranslations.In(ctx, general.Name), config.From(ctx).App.Name),
		Tagline:    general.TaglineTranslations.In(ctx, general.Tagline),
		BrandColor: identity.BrandColor,
	}
	for target, file := range map[*string]settings.File{&site.Logo: identity.Logo, &site.LogoDark: identity.LogoDark, &site.Favicon: identity.Favicon} {
		if file.Empty() {
			continue
		}
		if *target, err = FileURL(ctx, file.Disk, file.Path); err != nil {
			return Site{}, err
		}
	}

	return site, nil
}

// Head names every page after the site and gives it the site's favicon and
// colour.
func (s Site) Head() head.Head {
	h := head.Head{TitleTemplate: "%s · " + strings.ReplaceAll(s.Name, "%s", "% s"), SiteName: s.Name}
	if s.Favicon != "" {
		kind := "image/png"
		if strings.HasSuffix(strings.ToLower(s.Favicon), ".ico") {
			kind = "image/x-icon"
		}
		h.Icons = []head.Icon{{Href: s.Favicon, Type: kind}}
	}
	if s.BrandColor != "" {
		h.ThemeColors = []head.ThemeColor{{Color: s.BrandColor}}
	}

	return h
}
