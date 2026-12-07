// Package translationimports reads a language's translations from a JSON
// file, as exported, into the admins' edits.
package translationimports

import (
	"context"
	"encoding/json"
	"io"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/audit"
	"app/i18n"
	"app/models"
	"app/services"
)

type ImportForm struct {
	Locale string      `json:"locale"`
	File   *web.Upload `json:"file"`

	codes []string
}

func (f *ImportForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Locale, rule.Required, rule.In(f.codes...)).Label("language"),
		rule.Field(&f.File, rule.Required, rule.File, rule.Extensions("json"), rule.Max(1024)),
	)
}

// Store imports the file's translations as edits of the chosen language.
// It takes only texts the application has, whose placeholders match, so a
// file from another version or a careless edit can't break a page; a
// translation equal to the shipped one clears the edit instead.
func Store(r *web.Request) *web.Response {
	translator := services.From(r).Translator
	form := ImportForm{codes: translator.Codes()}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	dictionary, err := read(form.File)
	if err != nil {
		return web.Invalid("file", i18n.T(r, "This isn't a translations file. Export one to see the format."))
	}

	var imported, skipped int
	shipped := translator.Shipped(form.Locale)
	// One audit entry stands for the whole import, rather than one per text.
	err = db.Transaction(event.Muted(r), func(ctx context.Context) error {
		for group, texts := range dictionary {
			sources := translator.Sources(group)
			for source, value := range texts {
				if !slices.Contains(i18n.Groups, group) || !slices.Contains(sources, source) || value == "" ||
					!slices.Equal(i18n.Placeholders(source), i18n.Placeholders(value)) {
					skipped++
					continue
				}

				key := db.Values{"locale": form.Locale, "group_name": group, "source": source}
				if value == shipped[group][source] {
					if _, err := model.Query[models.Translation]().
						WhereEq("locale", form.Locale).WhereEq("group_name", group).WhereEq("source", source).Delete(ctx); err != nil {
						return err
					}
				} else if _, _, err := model.UpdateOrCreate[models.Translation](ctx, key, db.Values{"value": value}); err != nil {
					return err
				}
				imported++
			}
		}

		return audit.Record(ctx, audit.Entry{
			Event: "imported",
			Type:  "translations",
			New:   map[string]any{"locale": form.Locale, "imported": imported, "skipped": skipped},
		})
	})
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.TouchTranslations(r); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", i18n.T(r, "Imported :imported translations, skipped :skipped.",
		i18n.Args{"imported": imported, "skipped": skipped}))

	return web.Back()
}

func read(upload *web.Upload) (i18n.Dictionary, error) {
	file, err := upload.Open()
	if err != nil {
		return nil, err
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		return nil, err
	}
	var dictionary i18n.Dictionary
	if err := json.Unmarshal(data, &dictionary); err != nil {
		return nil, err
	}

	return dictionary, nil
}
