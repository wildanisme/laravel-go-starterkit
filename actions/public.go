package actions

import (
	"context"
	"slices"

	"go.laravel.com/inertia"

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

	page := inertia.Props{
		"public.description": general.DescriptionTranslations.In(ctx, general.Description),
		"public.contact":     map[string]string{"email": general.Email, "phone": general.Phone, "address": general.Address},
		"public.social":      links,
	}
	for key, value := range props {
		page[key] = value
	}

	return page, nil
}
