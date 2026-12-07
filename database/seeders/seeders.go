package seeders

import (
	laravel "go.laravel.com"
)

var All = []laravel.Seeder{
	{Name: "languages", Run: languages},
	{Name: "menus", Run: menus},
	{Name: "roles", Run: roles},
	{Name: "users", Run: users},
	{Name: "demo", Run: demo, WithoutEvents: true},
}
