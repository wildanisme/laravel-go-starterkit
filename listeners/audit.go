package listeners

import (
	"context"
	"reflect"

	laravel "go.laravel.com"
	"go.laravel.com/model"

	"app/audit"
)

func audited[M any](auditableType string) []laravel.Listener {
	return []laravel.Listener{
		laravel.ListenAtDispatch(func(ctx context.Context, e model.Created[M]) error {
			values, id, err := audit.Attributes(e.Model)
			if err != nil {
				return err
			}

			return audit.Record(ctx, audit.Entry{Event: "created", Type: auditableType, ID: id, New: values})
		}),
		laravel.ListenAtDispatch(func(ctx context.Context, e model.Updated[M]) error {
			old, changed := diff(e.Changes)
			if len(changed) == 0 {
				return nil
			}
			_, id, err := audit.Attributes(e.Model)
			if err != nil {
				return err
			}

			return audit.Record(ctx, audit.Entry{Event: updateEvent(e), Type: auditableType, ID: id, Old: old, New: changed})
		}),
		laravel.ListenAtDispatch(func(ctx context.Context, e model.Deleted[M]) error {
			values, id, err := audit.Attributes(e.Model)
			if err != nil {
				return err
			}

			return audit.Record(ctx, audit.Entry{Event: "deleted", Type: auditableType, ID: id, Old: values})
		}),
	}
}

func diff(changes []model.Change) (old, changed map[string]any) {
	old, changed = map[string]any{}, map[string]any{}
	for _, change := range changes {
		if audit.IsHidden(change.Column) {
			continue
		}
		old[change.Column] = change.Old
		changed[change.Column] = change.New
	}

	return old, changed
}

func updateEvent[M any](e model.Updated[M]) string {
	change, ok := e.Changed("deleted_at")
	if !ok {
		return "updated"
	}
	if isNil(change.New) {
		return "restored"
	}

	return "trashed"
}

func isNil(value any) bool {
	if value == nil {
		return true
	}
	v := reflect.ValueOf(value)

	return v.Kind() == reflect.Pointer && v.IsNil()
}
