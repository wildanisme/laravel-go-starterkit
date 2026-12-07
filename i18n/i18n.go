// Package i18n translates the application's English source text. Each
// dictionary maps the English text, grouped by where it appears, to the
// text in one language; text without an entry stays in English.
package i18n

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"regexp"
	"sort"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
)

const (
	Validation = "validation"
	Attributes = "attributes"
)

// Dictionary maps a group, then English text, to its translation.
type Dictionary map[string]map[string]string

type Translator struct {
	dictionaries map[string]Dictionary

	mu        sync.Mutex
	templates map[string][]template
}

func Load(files fs.FS) (*Translator, error) {
	names, err := fs.Glob(files, "*.json")
	if err != nil {
		return nil, err
	}

	t := &Translator{dictionaries: map[string]Dictionary{}, templates: map[string][]template{}}
	for _, name := range names {
		data, err := fs.ReadFile(files, name)
		if err != nil {
			return nil, err
		}
		var dictionary Dictionary
		if err := json.Unmarshal(data, &dictionary); err != nil {
			return nil, fmt.Errorf("i18n: read %s: %w", name, err)
		}
		t.dictionaries[strings.TrimSuffix(name, ".json")] = dictionary
	}

	return t, nil
}

// Text returns text's translation in group, or text itself.
func (t *Translator) Text(locale, group, text string) string {
	if translated, ok := t.dictionaries[locale][group][text]; ok && translated != "" {
		return translated
	}

	return text
}

// Validation translates a message the validator has already rendered, such
// as "The email address field is required.": it finds the English template
// the message came from, translates the values put into it, and renders the
// translated template...
func (t *Translator) Validation(locale, message string) string {
	if translated := t.Text(locale, Validation, message); translated != message {
		return translated
	}

	for _, tmpl := range t.templatesFor(locale) {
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
			if name == "attribute" || name == "other" || name == "Attribute" {
				value = t.Text(locale, Attributes, value)
			}
			if name == "Attribute" {
				return capitalize(value)
			}

			return value
		})
	}

	return message
}

type template struct {
	pattern      *regexp.Regexp
	placeholders []string
	source       string
	translation  string
	literal      int
}

var placeholder = regexp.MustCompile(`:([A-Za-z]+)`)

// templatesFor compiles locale's validation templates once, most specific
// first: "must be :size characters." beats "must be :size." because more of
// it is fixed text.
func (t *Translator) templatesFor(locale string) []template {
	t.mu.Lock()
	defer t.mu.Unlock()

	if templates, ok := t.templates[locale]; ok {
		return templates
	}

	var templates []template
	for source, translation := range t.dictionaries[locale][Validation] {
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

	t.templates[locale] = templates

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
