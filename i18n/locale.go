package i18n

import (
	"context"
	"slices"
	"strings"
)

type localeKey struct{}

func WithLocale(ctx context.Context, locale string) context.Context {
	return context.WithValue(ctx, localeKey{}, locale)
}

// Locale returns the language ctx's request is shown in, or fallback when
// nothing has chosen one, such as in a job or a command.
func Locale(ctx context.Context, fallback string) string {
	if locale, ok := ctx.Value(localeKey{}).(string); ok && locale != "" {
		return locale
	}

	return fallback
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
