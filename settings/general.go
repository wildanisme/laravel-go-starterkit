package settings

import "app/i18n"

// General names the site and how to reach whoever runs it. The name,
// tagline and description may be written per language, falling back to
// the plain field.
type General struct {
	Name                    string            `json:"name"`
	NameTranslations        i18n.Translations `json:"name_translations"`
	Tagline                 string            `json:"tagline"`
	TaglineTranslations     i18n.Translations `json:"tagline_translations"`
	Description             string            `json:"description"`
	DescriptionTranslations i18n.Translations `json:"description_translations"`
	Email                   string            `json:"email"`
	Phone                   string            `json:"phone"`
	Address                 string            `json:"address"`
}

func (General) Section() string { return "general" }
