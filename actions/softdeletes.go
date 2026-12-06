package actions

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

func SoftDelete[M any](ctx context.Context, m *M) error {
	return model.Update(ctx, m, db.Values{"deleted_at": date.Now(ctx)})
}

func Restore[M any](ctx context.Context, m *M) error {
	return model.Update(ctx, m, db.Values{"deleted_at": nil})
}
