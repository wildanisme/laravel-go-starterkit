package seeders

import (
	laravel "go.laravel.com"
)

var All = []laravel.Seeder{
	{Name: "menus", Run: menus},
}
