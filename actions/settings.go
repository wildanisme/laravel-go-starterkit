package actions

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/audit"
	"app/models"
	"app/services"
	"app/settings"
)

// settingsVersionKey changes whenever a section is saved, so every server
// reloads the settings on its next read, as with translations.
const settingsVersionKey = "settings:version"

// RefreshSettings reloads the saved sections when they changed since this
// process last loaded them.
func RefreshSettings(ctx context.Context) error {
	store := services.From(ctx).Settings

	version, _, err := cache.Get[string](ctx, settingsVersionKey)
	if err != nil {
		return err
	}
	if loaded, ok := store.Version(); ok && loaded == version {
		return nil
	}

	rows, err := model.Query[models.Setting]().Get(ctx)
	if err != nil {
		return err
	}
	values := map[string]json.RawMessage{}
	for _, row := range rows {
		values[row.Section] = row.Values.V
	}
	store.Reload(version, values)

	return nil
}

// Settings returns section T as currently saved.
func Settings[T settings.Section](ctx context.Context) (T, error) {
	if err := RefreshSettings(ctx); err != nil {
		var zero T
		return zero, err
	}

	return settings.Get[T](services.From(ctx).Settings), nil
}

// SaveSettings stores section, records the change in the audit log with
// secrets hidden, and has every server read it on its next request.
func SaveSettings[T settings.Section](ctx context.Context, section T) error {
	old, err := Settings[T](ctx)
	if err != nil {
		return err
	}
	encoded, err := json.Marshal(section)
	if err != nil {
		return err
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		_, _, err := model.UpdateOrCreate[models.Setting](ctx,
			db.Values{"section": section.Section()},
			db.Values{"values": db.JSON[json.RawMessage]{V: encoded}})
		if err != nil {
			return err
		}

		return audit.Record(ctx, audit.Entry{
			Event: "updated",
			Type:  "settings." + section.Section(),
			Old:   auditable(old),
			New:   auditable(section),
		})
	})
	if err != nil {
		return err
	}

	return cache.Put(ctx, settingsVersionKey, rand.Text(), 10*365*24*time.Hour)
}

func auditable(section any) map[string]any {
	if redactor, ok := section.(settings.Redactor); ok {
		section = redactor.Redacted()
	}
	encoded, _ := json.Marshal(section)
	var values map[string]any
	_ = json.Unmarshal(encoded, &values)

	return values
}
