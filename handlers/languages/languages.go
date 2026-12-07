// Package languages manages the languages the application is offered in.
package languages

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/i18n"
	"app/models"
)

type LanguageForm struct {
	Code      string `json:"code"`
	Name      string `json:"name"`
	IsActive  bool   `json:"is_active"`
	IsDefault bool   `json:"is_default"`
	SortOrder int    `json:"sort_order"`

	language *models.Language
}

func (f *LanguageForm) Rules() validation.Rules {
	code := []validation.Rule{rule.Required, rule.Max(3),
		rule.Regex(`^[a-z]{2,3}$`).Message("Use the language's two- or three-letter code, like id or en."),
		model.Unique[models.Language]()}
	if f.language != nil {
		code = nil
	}

	return validation.For(f,
		rule.Field(&f.Code, code...),
		rule.Field(&f.Name, rule.Required, rule.Max(50)),
		rule.Field(&f.SortOrder, rule.Min(0), rule.Max(1000)).Label("sort order"),
	)
}

func Index(r *web.Request) *web.Response {
	languages, err := model.Query[models.Language]().
		OrderByDesc("is_default").
		OrderBy("sort_order").
		OrderBy("code").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if languages == nil {
		languages = []models.Language{}
	}

	head.Merge(r, head.Head{Title: i18n.T(r, "Languages")})

	return inertia.Render("languages/Index", inertia.Props{"languages": languages})
}

func Create(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: i18n.T(r, "New language")})

	return inertia.Render("languages/Create", nil)
}

func Store(r *web.Request) *web.Response {
	var form LanguageForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}
	if form.IsDefault && !form.IsActive {
		return web.Invalid("is_active", i18n.T(r, "The default language must stay active."))
	}

	language := models.Language{Code: form.Code, Name: form.Name, IsActive: form.IsActive, SortOrder: form.SortOrder}
	err := db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &language); err != nil {
			return err
		}
		if form.IsDefault {
			return makeDefault(ctx, &language)
		}

		return nil
	})
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.TouchTranslations(r); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", i18n.T(r, "Language added."))

	return web.RedirectRoute("languages.index")
}

func Edit(r *web.Request) *web.Response {
	language, err := model.FromRoute[models.Language](r, "language")
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: i18n.T(r, "Edit :name", i18n.Args{"name": language.Name})})

	return inertia.Render("languages/Edit", inertia.Props{"language": language})
}

func Update(r *web.Request) *web.Response {
	language, err := model.FromRoute[models.Language](r, "language")
	if err != nil {
		return web.Fail(err)
	}

	form := LanguageForm{language: &language}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}
	// There is always one default, so it moves by choosing another
	// language, never by clearing this one.
	if language.IsDefault && !form.IsDefault {
		return web.Invalid("is_default", i18n.T(r, "Make another language the default instead."))
	}
	if form.IsDefault && !form.IsActive {
		return web.Invalid("is_active", i18n.T(r, "The default language must stay active."))
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		values := db.Values{"name": form.Name, "is_active": form.IsActive, "sort_order": form.SortOrder}
		if err := model.Update(ctx, &language, values); err != nil {
			return err
		}
		if form.IsDefault && !language.IsDefault {
			return makeDefault(ctx, &language)
		}

		return nil
	})
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.TouchTranslations(r); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", i18n.T(r, "Language updated."))

	return web.RedirectRoute("languages.index")
}

// Destroy removes a language and the translations written for it. People
// who chose it see their next choice, as when a language is switched off.
func Destroy(r *web.Request) *web.Response {
	language, err := model.FromRoute[models.Language](r, "language")
	if err != nil {
		return web.Fail(err)
	}
	if language.IsDefault {
		return web.Invalid("language", i18n.T(r, "The default language cannot be deleted. Make another language the default first."))
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if _, err := model.Query[models.Translation]().WhereEq("locale", language.Code).Delete(ctx); err != nil {
			return err
		}

		return model.Delete(ctx, &language)
	})
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.TouchTranslations(r); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", i18n.T(r, "Language deleted."))

	return web.RedirectRoute("languages.index")
}

func makeDefault(ctx context.Context, language *models.Language) error {
	if _, err := model.Query[models.Language]().WhereNe("id", language.ID).WhereEq("is_default", true).
		Update(ctx, db.Values{"is_default": false}); err != nil {
		return err
	}

	return model.Update(ctx, language, db.Values{"is_default": true})
}
