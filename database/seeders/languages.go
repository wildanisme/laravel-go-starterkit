package seeders

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// languages seeds the two languages the kit ships dictionaries for.
// Indonesian is the default; rerunning keeps whatever an admin changed.
func languages(ctx context.Context) error {
	exists, err := model.Query[models.Language]().Exists(ctx)
	if err != nil || exists {
		return err
	}

	for i, seed := range []models.Language{
		{Code: "id", Name: "Bahasa Indonesia", IsDefault: true},
		{Code: "en", Name: "English"},
	} {
		_, _, err := model.FirstOrCreate[models.Language](ctx,
			db.Values{"code": seed.Code},
			db.Values{"name": seed.Name, "is_default": seed.IsDefault, "is_active": true, "sort_order": i},
		)
		if err != nil {
			return err
		}
	}

	return nil
}
