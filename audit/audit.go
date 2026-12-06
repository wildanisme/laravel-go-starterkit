package audit

import (
	"context"
	"encoding/json"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type Entry struct {
	Event  string
	Type   string
	ID     *int64
	Old    map[string]any
	New    map[string]any
	UserID *int64
}

var hidden = map[string]bool{
	"password":       true,
	"remember_token": true,
	"updated_at":     true,
}

func Record(ctx context.Context, entry Entry) error {
	log := models.AuditLog{
		UserID:    entry.UserID,
		Event:     entry.Event,
		OldValues: jsonOrNil(entry.Old),
		NewValues: jsonOrNil(entry.New),
	}
	if log.UserID == nil {
		log.UserID = models.ActorID(ctx)
	}
	if entry.Type != "" {
		log.AuditableType = &entry.Type
	}
	log.AuditableID = entry.ID

	if req, ok := requestFrom(ctx); ok {
		log.IPAddress = &req.ip
		log.UserAgent = &req.userAgent
		// The start and stop events are written by the super-admin themselves,
		// so an impersonator equal to the actor is not an impersonation...
		if req.impersonator != nil && (log.UserID == nil || *req.impersonator != *log.UserID) {
			log.ImpersonatorID = req.impersonator
		}
	}

	if err := model.Create(ctx, &log); err != nil {
		return fmt.Errorf("audit: record %s: %w", entry.Event, err)
	}

	return nil
}

func Attributes(m any) (map[string]any, *int64, error) {
	encoded, err := json.Marshal(m)
	if err != nil {
		return nil, nil, err
	}

	var values map[string]any
	if err := json.Unmarshal(encoded, &values); err != nil {
		return nil, nil, err
	}

	var id *int64
	if raw, ok := values["id"].(float64); ok {
		id = new(int64(raw))
	}

	return visible(values), id, nil
}

func visible(values map[string]any) map[string]any {
	kept := map[string]any{}
	for column, value := range values {
		if hidden[column] {
			continue
		}
		if _, nested := value.(map[string]any); nested {
			continue
		}
		if _, list := value.([]any); list {
			continue
		}
		kept[column] = value
	}

	return kept
}

func jsonOrNil(values map[string]any) *db.JSON[map[string]any] {
	if len(values) == 0 {
		return nil
	}

	return new(db.NewJSON(values))
}

func IsHidden(column string) bool {
	return hidden[column]
}
