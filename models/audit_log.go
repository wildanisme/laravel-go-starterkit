package models

import (
	"time"

	"go.laravel.com/db"
)

type AuditLog struct {
	ID             int64                    `json:"id"`
	UserID         *int64                   `json:"user_id"`
	Event          string                   `json:"event"`
	AuditableType  *string                  `json:"auditable_type"`
	AuditableID    *int64                   `json:"auditable_id"`
	OldValues      *db.JSON[map[string]any] `json:"old_values"`
	NewValues      *db.JSON[map[string]any] `json:"new_values"`
	IPAddress      *string                  `json:"ip_address"`
	UserAgent      *string                  `json:"user_agent"`
	ImpersonatorID *int64                   `json:"impersonator_id"`
	CreatedAt      time.Time                `json:"created_at" db:",default"`

	User         *User `json:"user,omitzero" model:"belongs_to"`
	Impersonator *User `json:"impersonator,omitzero" model:"belongs_to"`
}
