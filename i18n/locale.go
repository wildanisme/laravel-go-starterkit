package i18n

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

type localeKey struct{}

type translatorKey struct{}

// Args fills the :name placeholders of a translated text.
type Args map[string]any

func WithLocale(ctx context.Context, locale string) context.Context {
	return context.WithValue(ctx, localeKey{}, locale)
}

// With makes T speak locale for everything that runs with ctx, such as a
// request after the locale middleware or a job mailing one recipient.
func With(ctx context.Context, translator *Translator, locale string) context.Context {
	return WithLocale(context.WithValue(ctx, translatorKey{}, translator), locale)
}

// Locale returns the language ctx's request is shown in, or fallback when
// nothing has chosen one, such as in a job or a command.
func Locale(ctx context.Context, fallback string) string {
	if locale, ok := ctx.Value(localeKey{}).(string); ok && locale != "" {
		return locale
	}

	return fallback
}

// T translates a text the server sends in ctx's language, then fills its
// placeholders. Without a translator in ctx, as in a console command, the
// English text is used as written.
func T(ctx context.Context, text string, args ...Args) string {
	if translator, ok := ctx.Value(translatorKey{}).(*Translator); ok {
		text = translator.Text(Locale(ctx, translator.Default()), Messages, text)
	}

	return Fill(text, args...)
}

// Fill puts args into text's :name placeholders, leaving unknown ones as
// they are, the same way the frontend's t() does.
func Fill(text string, args ...Args) string {
	if len(args) == 0 {
		return text
	}

	return render(text, func(name string) string {
		for _, set := range args {
			if value, ok := set[name]; ok {
				return toString(value)
			}
		}

		return ":" + name
	})
}

// Preferred lists the base languages of an Accept-Language header, most
// wanted first: "id-ID,id;q=0.9,en;q=0.8" gives id, en. Weights are taken
// in the order browsers send them, which is already by preference...
func Preferred(header string) []string {
	var codes []string
	for part := range strings.SplitSeq(header, ",") {
		tag, _, _ := strings.Cut(strings.TrimSpace(part), ";")
		base, _, _ := strings.Cut(tag, "-")
		base = strings.ToLower(strings.TrimSpace(base))
		if base != "" && base != "*" && !slices.Contains(codes, base) {
			codes = append(codes, base)
		}
	}

	return codes
}

func toString(value any) string {
	if s, ok := value.(string); ok {
		return s
	}

	return fmt.Sprint(value)
}

// PublicPath is path, such as /about, on the public site in locale: as is
// for the default language, under /<locale> for the others.
func PublicPath(defaultLocale, locale, path string) string {
	if locale == defaultLocale {
		return path
	}
	if path == "/" {
		return "/" + locale
	}

	return "/" + locale + path
}
