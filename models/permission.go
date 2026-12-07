package models

import (
	"context"
	"time"
)

type Permission struct {
	ID        int64     `json:"id"`
	MenuID    int64     `json:"menu_id"`
	Action    string    `json:"action"`
	Name      string    `json:"name"`
	Label     string    `json:"label"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Menu       *Menu  `json:"menu,omitzero" model:"belongs_to"`
	Roles      []Role `json:"roles,omitzero" model:"belongs_to_many"`
	RolesCount *int   `json:"roles_count,omitzero" model:"count"`
}

// Localize shows the permission's menu in ctx's language.
func (p *Permission) Localize(ctx context.Context) {
	if p.Menu != nil {
		p.Menu.Localize(ctx)
	}
}
