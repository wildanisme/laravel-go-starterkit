// Package socialsettings edits the links to the site's social accounts.
package socialsettings

import (
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/i18n"
	"app/settings"
)

type SocialForm struct {
	Facebook  string `json:"facebook"`
	Instagram string `json:"instagram"`
	X         string `json:"x"`
	YouTube   string `json:"youtube"`
	TikTok    string `json:"tiktok"`
	LinkedIn  string `json:"linkedin"`
	WhatsApp  string `json:"whatsapp"`
}

func (f *SocialForm) Rules() validation.Rules {
	link := func(field *string) rule.FieldRules {
		return rule.Field(field, rule.URL, rule.Regex(`^https://`).Message("Use a link that starts with https://."), rule.Max(255))
	}

	return validation.For(f,
		link(&f.Facebook), link(&f.Instagram), link(&f.X).Label("X"), link(&f.YouTube).Label("YouTube"),
		link(&f.TikTok).Label("TikTok"), link(&f.LinkedIn).Label("LinkedIn"), link(&f.WhatsApp).Label("WhatsApp"),
	)
}

func (f *SocialForm) links() map[string]string {
	links := map[string]string{}
	for network, url := range map[string]string{
		"facebook": f.Facebook, "instagram": f.Instagram, "x": f.X, "youtube": f.YouTube,
		"tiktok": f.TikTok, "linkedin": f.LinkedIn, "whatsapp": f.WhatsApp,
	} {
		if url != "" {
			links[network] = url
		}
	}

	return links
}

func Edit(r *web.Request) *web.Response {
	social, err := actions.Settings[settings.Social](r)
	if err != nil {
		return web.Fail(err)
	}
	links := social.Links
	if links == nil {
		links = map[string]string{}
	}

	head.Merge(r, head.Head{Title: i18n.T(r, "Site settings")})

	return inertia.Render("site-settings/Social", inertia.Props{"links": links, "networks": settings.Networks})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[SocialForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.SaveSettings(r, settings.Social{Links: form.links()}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", i18n.T(r, "Settings saved."))

	return web.RedirectRoute("site-settings.social.edit")
}
