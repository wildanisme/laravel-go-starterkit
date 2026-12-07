// Package translations lets admins edit the translations that ship with
// the application, one text at a time.
package translations

import (
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/i18n"
	"app/models"
	"app/services"
)

type Filters struct {
	Locale string `json:"locale"`
	Group  string `json:"group"`
	Search string `json:"search"`
	Status string `json:"status"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Search, rule.Max(100)),
		rule.Field(&f.Status, rule.In("", "missing", "edited")),
	)
}

// Row is one text as the editor shows it.
type Row struct {
	Source string `json:"source"`
	// Shipped is the translation that ships with the code, if any.
	Shipped string `json:"shipped"`
	// Edited is an admin's translation, which replaces Shipped.
	Edited   string `json:"edited"`
	EditedID int64  `json:"edited_id"`
	// Fallback is what shows while this language has neither.
	Fallback     string   `json:"fallback"`
	Placeholders []string `json:"placeholders"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	translator := services.From(r).Translator
	if !slices.Contains(translator.Codes(), filters.Locale) {
		filters.Locale = editableDefault(translator)
	}
	if !slices.Contains(i18n.Groups, filters.Group) {
		filters.Group = i18n.UI
	}

	edited, err := model.Query[models.Translation]().
		WhereEq("locale", filters.Locale).
		WhereEq("group_name", filters.Group).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	editedBySource := map[string]models.Translation{}
	for _, translation := range edited {
		editedBySource[translation.Source] = translation
	}

	shipped := translator.Shipped(filters.Locale)[filters.Group]
	fallbacks := map[string]string{}
	if filters.Locale != translator.Default() {
		fallbacks = translator.Resolved(translator.Default(), filters.Group)
	}

	search := strings.ToLower(filters.Search)
	rows := []Row{}
	for _, source := range translator.Sources(filters.Group) {
		row := Row{Source: source, Shipped: shipped[source], Placeholders: i18n.Placeholders(source)}
		if translation, ok := editedBySource[source]; ok {
			row.Edited, row.EditedID = translation.Value, translation.ID
		}
		row.Fallback = fallbacks[source]
		if row.Fallback == "" {
			row.Fallback = source
		}

		switch {
		case filters.Status == "missing" && (row.Shipped != "" || row.Edited != "" || filters.Locale == i18n.SourceLocale):
			continue
		case filters.Status == "edited" && row.Edited == "":
			continue
		case search != "" && !strings.Contains(strings.ToLower(source+"\n"+row.Shipped+"\n"+row.Edited), search):
			continue
		}
		rows = append(rows, row)
	}

	page := r.Page(25)
	start := min(page.Offset(), len(rows))
	end := min(start+page.Size, len(rows))
	paginated := pagination.New(rows[start:end], len(rows), page).WithQueryString().OnEachSide(1)

	head.Merge(r, head.Head{Title: i18n.T(r, "Translations")})

	return inertia.Render("translations/Index", inertia.Props{
		"rows":         paginated,
		"filters":      filters,
		"groups":       i18n.Groups,
		"sourceLocale": i18n.SourceLocale,
	})
}

// editableDefault opens the editor on the first language that needs
// translating, rather than on English, the source text.
func editableDefault(translator *i18n.Translator) string {
	for _, code := range translator.Codes() {
		if code != i18n.SourceLocale {
			return code
		}
	}

	return translator.Default()
}

type TranslationForm struct {
	Locale string `json:"locale"`
	Group  string `json:"group"`
	Source string `json:"source"`
	Value  string `json:"value"`

	codes []string
}

func (f *TranslationForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Locale, rule.Required, rule.In(f.codes...)).Label("language"),
		rule.Field(&f.Group, rule.Required, rule.In(i18n.Groups...)),
		rule.Field(&f.Source, rule.Required),
		rule.Field(&f.Value, rule.Required, rule.Max(2000)).Label("translation"),
	)
}

// Update saves an admin's translation of one text, in place of the one
// that ships with the code.
func Update(r *web.Request) *web.Response {
	translator := services.From(r).Translator
	form := TranslationForm{codes: translator.Codes()}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}
	if !slices.Contains(translator.Sources(form.Group), form.Source) {
		return web.Invalid("source", i18n.T(r, "This text isn't in the application."))
	}
	// A translation that loses or invents a placeholder would show a raw
	// :name, or drop a value, wherever the text appears.
	if want := i18n.Placeholders(form.Source); !slices.Equal(want, i18n.Placeholders(form.Value)) {
		return web.Invalid("value", i18n.T(r, "Keep the placeholders :list, no more and no fewer.",
			i18n.Args{"list": ":" + strings.Join(want, ", :")}))
	}

	_, _, err := model.UpdateOrCreate[models.Translation](r,
		db.Values{"locale": form.Locale, "group_name": form.Group, "source": form.Source},
		db.Values{"value": form.Value})
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.TouchTranslations(r); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", i18n.T(r, "Translation saved."))

	return web.Back()
}

// Destroy drops an admin's translation, so the shipped one shows again.
func Destroy(r *web.Request) *web.Response {
	translation, err := model.FromRoute[models.Translation](r, "translation")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &translation); err != nil {
		return web.Fail(err)
	}
	if err := actions.TouchTranslations(r); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", i18n.T(r, "Translation reset to the shipped text."))

	return web.Back()
}
