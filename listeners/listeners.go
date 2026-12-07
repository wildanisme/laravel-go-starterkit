package listeners

import (
	"slices"

	laravel "go.laravel.com"

	"app/models"
)

var All = slices.Concat(
	[]laravel.Listener{laravel.Listen(HandleExample)},
	audited[models.User]("users"),
	audited[models.Role]("roles"),
	audited[models.Menu]("menus"),
	audited[models.Permission]("permissions"),
	audited[models.Language]("languages"),
	audited[models.Translation]("translations"),
)
