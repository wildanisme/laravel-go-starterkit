package i18n

import "context"

// Translations holds a piece of content in the languages an admin wrote it
// in, keyed by language code. It sits beside the column it translates,
// which stays the text shown in every language without its own.
type Translations map[string]string

// In returns the text for ctx's language, or base when there is none.
func (t Translations) In(ctx context.Context, base string) string {
	if text := t[Locale(ctx, "")]; text != "" {
		return text
	}

	return base
}

// Collect keeps a form's translations for the languages in codes, dropping
// blank ones, so a form can send an input for every language and leave
// empty those it has no text for. Values are pointers because a blank
// input arrives as null.
func Collect(input map[string]*string, codes []string) Translations {
	clean := Translations{}
	for _, code := range codes {
		if text := input[code]; text != nil && *text != "" {
			clean[code] = *text
		}
	}

	return clean
}
