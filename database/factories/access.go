package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Role = factory.New(func(fake *factory.Faker) models.Role {
	name := fake.Unique().Slug()

	return models.Role{Name: name, Label: fake.Words(2)}
})

var Menu = factory.New(func(fake *factory.Faker) models.Menu {
	key := fake.Unique().Slug()
	path := "/" + key

	return models.Menu{Key: key, Title: fake.Words(2), Path: &path}
})

var Permission = factory.New(func(fake *factory.Faker) models.Permission {
	action := fake.Unique().Slug()

	return models.Permission{Action: action, Name: "test." + action, Label: fake.Words(2)}
}).For("menu", Menu)

func Inactive(_ *factory.Faker, user *models.User) {
	user.IsActive = new(false)
}

func InactiveMenu(_ *factory.Faker, menu *models.Menu) {
	menu.IsActive = new(false)
}
