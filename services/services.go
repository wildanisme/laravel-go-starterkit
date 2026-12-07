package services

import (
	"app/i18n"
	"app/resources"
	"app/settings"
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	// Registration lets visitors create their own accounts. It is off unless
	// turned on, since an admin console rarely wants strangers signing up;
	// admins add users from the Users page.
	Registration bool

	// FirstAdmin is the super-admin that db:seed creates in production, and
	// the defaults admin:create offers, so an unattended deploy can create
	// one without the well-known development account...
	FirstAdmin FirstAdmin

	Translator *i18n.Translator
	Settings   *settings.Store
}

type FirstAdmin struct {
	Name     string
	Email    string
	Password string
}

func New(env *config.Env, app *laravel.App) Services {
	// The dictionaries are embedded in the binary, so a broken one is a build
	// mistake that the i18n tests catch, not something to recover from...
	translator, err := i18n.Load(resources.Lang)
	if err != nil {
		panic(err)
	}

	return Services{
		Translator:   translator,
		Settings:     settings.NewStore(),
		Registration: env.Bool("REGISTRATION_ENABLED", false),
		FirstAdmin: FirstAdmin{
			Name:     env.String("ADMIN_NAME", "Administrator"),
			Email:    env.String("ADMIN_EMAIL", ""),
			Password: env.String("ADMIN_PASSWORD", ""),
		},
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
