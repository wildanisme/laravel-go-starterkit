package menupositions

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Move struct {
	Direction string `json:"direction"`
}

func (f *Move) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Direction, rule.Required, rule.In("up", "down")))
}

func Update(r *web.Request) *web.Response {
	menu, err := model.Query[models.Menu]().Scope(models.WithoutTrashed).FromRoute(r, "menu")
	if err != nil {
		return web.Fail(err)
	}

	move, err := r.Validate[Move]()
	if err != nil {
		return web.Fail(err)
	}

	offset := 1
	if move.Direction == "up" {
		offset = -1
	}
	if err := actions.MoveMenu(r, &menu, offset); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
