// Package i18n translates the application's English source text. A
// dictionary maps the English text, grouped by where it appears, to the
// text in one language. The dictionaries in resources/lang ship with the
// code; translations admins edit are laid over them, and text that neither
// translates falls back to the default language, then stays in English.
package i18n

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync/atomic"
	"unicode"
	"unicode/utf8"
)

// SourceLocale is the language the application's text is written in.
const SourceLocale = "en"

const (
	// UI holds the text the frontend shows.
	UI = "ui"
	// Messages holds the text the server sends: toasts, page titles, and
	// the errors handlers report themselves.
	Messages   = "messages"
	Validation = "validation"
	Attributes = "attributes"
)

// Groups lists every group, in the order the translation editor shows them.
var Groups = []string{UI, Messages, Validation, Attributes}

// Dictionary maps a group, then English text, to its translation.
type Dictionary map[string]map[string]string

type Language struct {
	Code    string `json:"code"`
	Name    string `json:"name"`
	Default bool   `json:"-"`
}

// Override is one translation stored in the database.
type Override struct {
	Locale string
	Group  string
	Source string
	Value  string
}

type Translator struct {
	files   map[string]Dictionary
	current atomic.Pointer[snapshot]
}

// snapshot is everything a request reads, swapped whole on reload so a
// request never sees half of an update.
type snapshot struct {
	version      string
	loaded       bool
	languages    []Language
	defaultCode  string
	dictionaries map[string]Dictionary
	templates    map[string][]template
}

func Load(files fs.FS) (*Translator, error) {
	names, err := fs.Glob(files, "*.json")
	if err != nil {
		return nil, err
	}

	t := &Translator{files: map[string]Dictionary{}}
	for _, name := range names {
		data, err := fs.ReadFile(files, name)
		if err != nil {
			return nil, err
		}
		var dictionary Dictionary
		if err := json.Unmarshal(data, &dictionary); err != nil {
			return nil, fmt.Errorf("i18n: read %s: %w", name, err)
		}
		t.files[strings.TrimSuffix(name, ".json")] = dictionary
	}
	t.current.Store(t.build("", false, nil, nil))

	return t, nil
}

// Reload lays overrides over the shipped dictionaries and records the
// active languages, as of version.
func (t *Translator) Reload(version string, languages []Language, overrides []Override) {
	t.current.Store(t.build(version, true, languages, overrides))
}

// Version reports the version last loaded, and whether anything has been.
func (t *Translator) Version() (string, bool) {
	s := t.current.Load()

	return s.version, s.loaded
}

// Languages lists the active languages, default first.
func (t *Translator) Languages() []Language {
	return t.current.Load().languages
}

// Codes lists the offered languages' codes, the default first.
func (t *Translator) Codes() []string {
	var codes []string
	for _, language := range t.Languages() {
		codes = append(codes, language.Code)
	}

	return codes
}

// Default returns the default language's code, or SourceLocale when no
// language is stored.
func (t *Translator) Default() string {
	return t.current.Load().defaultCode
}

// Shipped reports the dictionary for locale that ships with the code.
func (t *Translator) Shipped(locale string) Dictionary {
	return t.files[locale]
}

// Sources lists, in order, every text of group that ships with a
// translation in some language: the texts the translation editor offers.
func (t *Translator) Sources(group string) []string {
	var sources []string
	for _, dictionary := range t.files {
		for source := range dictionary[group] {
			sources = append(sources, source)
		}
	}
	slices.Sort(sources)

	return slices.Compact(sources)
}

// Placeholders lists the distinct :names in text, lowercased and sorted, so
// a translation can be checked to keep its source's. Case is ignored since
// :Attribute and :attribute fill in the same value.
func Placeholders(text string) []string {
	var names []string
	for _, match := range placeholder.FindAllStringSubmatch(text, -1) {
		names = append(names, strings.ToLower(match[1]))
	}
	slices.Sort(names)

	return slices.Compact(names)
}

// Own returns the translations locale has of its own in group, shipped
// or edited, without what it would borrow from the default language.
func (t *Translator) Own(locale, group string) map[string]string {
	own := map[string]string{}
	for source, translated := range t.current.Load().dictionaries[locale][group] {
		if translated != "" {
			own[source] = translated
		}
	}

	return own
}

// Resolved returns every translation of group as locale reads it: the
// default language's entries with locale's own laid over them. English
// gets none, since its source text already is the translation.
func (t *Translator) Resolved(locale, group string) map[string]string {
	s := t.current.Load()
	resolved := map[string]string{}
	for _, code := range slices.Backward(s.chain(locale)) {
		for source, translated := range s.dictionaries[code][group] {
			if translated != "" {
				resolved[source] = translated
			}
		}
	}

	return resolved
}

// Text returns text's translation in group, or text itself.
func (t *Translator) Text(locale, group, text string) string {
	s := t.current.Load()
	for _, code := range s.chain(locale) {
		if translated := s.dictionaries[code][group][text]; translated != "" {
			return translated
		}
	}

	return text
}

// Validation translates a message the validator has already rendered, such
// as "The email address field is required.": it finds the English template
// the message came from, translates the values put into it, and renders the
// translated template...
func (t *Translator) Validation(locale, message string) string {
	s := t.current.Load()
	for _, code := range s.chain(locale) {
		if translated := s.dictionaries[code][Validation][message]; translated != "" {
			return translated
		}

		for _, tmpl := range s.templates[code] {
			match := tmpl.pattern.FindStringSubmatch(message)
			if match == nil {
				continue
			}

			values := map[string]string{}
			for i, name := range tmpl.placeholders {
				if _, seen := values[name]; !seen {
					values[name] = match[i+1]
				}
			}

			return render(tmpl.translation, func(name string) string {
				value := values[strings.ToLower(name)]
				switch strings.ToLower(name) {
				case "attribute", "other":
					value = t.Text(locale, Attributes, value)
				}
				if name == "Attribute" {
					return capitalize(value)
				}

				return value
			})
		}
	}

	// A rule's own message, set with Message, is written by the application
	// and kept with the other server text.
	return t.Text(locale, Messages, message)
}

// chain lists the languages to look text up in. English never falls back
// to the default language: the source text already is English.
func (s *snapshot) chain(locale string) []string {
	if locale == SourceLocale || locale == "" {
		return nil
	}
	if s.defaultCode == locale || s.defaultCode == SourceLocale {
		return []string{locale}
	}

	return []string{locale, s.defaultCode}
}

func (t *Translator) build(version string, loaded bool, languages []Language, overrides []Override) *snapshot {
	s := &snapshot{
		version:      version,
		loaded:       loaded,
		languages:    languages,
		defaultCode:  SourceLocale,
		dictionaries: map[string]Dictionary{},
		templates:    map[string][]template{},
	}
	for _, language := range languages {
		if language.Default {
			s.defaultCode = language.Code
		}
	}

	for locale, dictionary := range t.files {
		merged := Dictionary{}
		for group, entries := range dictionary {
			merged[group] = maps.Clone(entries)
		}
		s.dictionaries[locale] = merged
	}
	for _, o := range overrides {
		if s.dictionaries[o.Locale] == nil {
			s.dictionaries[o.Locale] = Dictionary{}
		}
		if s.dictionaries[o.Locale][o.Group] == nil {
			s.dictionaries[o.Locale][o.Group] = map[string]string{}
		}
		s.dictionaries[o.Locale][o.Group][o.Source] = o.Value
	}

	for locale, dictionary := range s.dictionaries {
		s.templates[locale] = compile(dictionary[Validation])
	}

	return s
}

type template struct {
	pattern      *regexp.Regexp
	placeholders []string
	source       string
	translation  string
	literal      int
}

var placeholder = regexp.MustCompile(`:([A-Za-z]+)`)

// compile turns validation templates into patterns, most specific first:
// "must be :size characters." beats "must be :size." because more of it is
// fixed text.
func compile(entries map[string]string) []template {
	var templates []template
	for source, translation := range entries {
		if !placeholder.MatchString(source) || translation == "" {
			continue
		}

		var pattern strings.Builder
		var names []string
		last := 0
		for _, loc := range placeholder.FindAllStringSubmatchIndex(source, -1) {
			pattern.WriteString(regexp.QuoteMeta(source[last:loc[0]]))
			pattern.WriteString("(.+?)")
			names = append(names, strings.ToLower(source[loc[2]:loc[3]]))
			last = loc[1]
		}
		pattern.WriteString(regexp.QuoteMeta(source[last:]))

		templates = append(templates, template{
			pattern:      regexp.MustCompile("^" + pattern.String() + "$"),
			placeholders: names,
			source:       source,
			translation:  translation,
			literal:      len(placeholder.ReplaceAllString(source, "")),
		})
	}
	sort.Slice(templates, func(i, j int) bool {
		if templates[i].literal != templates[j].literal {
			return templates[i].literal > templates[j].literal
		}

		return templates[i].source < templates[j].source
	})

	return templates
}

func render(template string, value func(name string) string) string {
	return placeholder.ReplaceAllStringFunc(template, func(token string) string {
		return value(token[1:])
	})
}

func capitalize(s string) string {
	r, size := utf8.DecodeRuneInString(s)
	if r == utf8.RuneError {
		return s
	}

	return string(unicode.ToUpper(r)) + s[size:]
}
