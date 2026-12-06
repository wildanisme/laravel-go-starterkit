package models

import (
	"context"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/db"
)

// ActorID returns the signed-in user's ID, or nil when the write comes from a
// job, command, seeder, or guest...
func ActorID(ctx context.Context) *int64 {
	id, err := strconv.ParseInt(auth.ID(ctx), 10, 64)
	if err != nil {
		return nil
	}

	return &id
}

func blameCreate(ctx context.Context, createdBy, updatedBy **int64) {
	actor := ActorID(ctx)
	if *createdBy == nil {
		*createdBy = actor
	}
	if *updatedBy == nil {
		*updatedBy = actor
	}
}

func blameUpdate(ctx context.Context, values db.Values) {
	actor := ActorID(ctx)
	if actor != nil {
		values["updated_by"] = *actor
	}

	deletedAt, softDeleting := values["deleted_at"]
	if !softDeleting {
		return
	}
	if deletedAt == nil {
		values["deleted_by"] = nil
	} else if actor != nil {
		values["deleted_by"] = *actor
	}
}
