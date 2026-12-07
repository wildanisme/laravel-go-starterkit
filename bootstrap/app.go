package bootstrap

import (
	"context"
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/audit"
	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/i18n"
	"app/jobs"
	"app/listeners"
	appmiddleware "app/middleware"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	// TRUSTED_PROXIES lists the load balancers allowed to report the
	// visitor's IP and scheme; without it the login throttle and the audit
	// log would see only the proxy's address...
	var proxies []string

	return laravel.Options{
		Configure: func(cfg *config.Config, env *config.Env) {
			proxies = env.List("TRUSTED_PROXIES")
		},
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			if len(proxies) > 0 {
				m.Proxies = proxies
			}
			m.Global.Prepend(appmiddleware.SecurityHeaders{HSTS: cfg.App.Env == config.Production})
			m.Global.Append(appmiddleware.LocalePrefix{AdminPrefix: routes.AdminPrefix})
			m.Web.Append(audit.Capture{})
			m.Web.Append(auth.Session[models.User]{})
			m.Web.Append(appmiddleware.SetLocale{AdminPrefix: routes.AdminPrefix})

			m.Web.Append(inertia.Middleware{
				Share:          share,
				ErrorPage:      "Error",
				EncryptHistory: true,
			})
		},
		Errors: web.Errors{Render: translateErrors},
		Users:  []laravel.UserProvider{laravel.Users[models.User](models.Users{})},
		Views:  resources.Views,

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	access, err := models.CurrentAccess(r)
	if err != nil {
		return nil, err
	}

	navigation := []actions.NavItem{}
	if auth.Check(r) {
		if navigation, err = actions.Navigation(r, access); err != nil {
			return nil, err
		}
	}

	impersonator, err := impersonatorOf(r)
	if err != nil {
		return nil, err
	}

	translator := services.From(r).Translator
	locale := i18n.Locale(r, translator.Default())
	version, _ := translator.Version()

	site, err := actions.SiteIdentity(r)
	if err != nil {
		return nil, err
	}
	head.Merge(r, site.Head())

	return inertia.Props{
		"name":              site.Name,
		"site":              site,
		"status":            r.Session().Get("status"),
		"auth.user":         models.CurrentUser(r),
		"auth.roles":        nonNil(access.Roles),
		"auth.permissions":  nonNil(access.Permissions),
		"auth.isSuperAdmin": access.IsSuperAdmin(),
		"auth.impersonator": impersonator,
		"navigation":        navigation,
		"adminPath":         routes.AdminPrefix,
		"features":          map[string]bool{"registration": services.From(r).Registration},
		"locale":            locale,
		// The browser keeps the dictionary between visits; a new language or
		// an edited translation changes the key, and with it the dictionary...
		"translations": inertia.Once(inertia.Func(func(context.Context) (any, error) {
			return translator.Resolved(locale, i18n.UI), nil
		})).As("i18n." + locale + "." + version),
		"languages": nonNil(translator.Languages()),
	}, nil
}

// impersonatorOf names the super-admin behind an impersonated session, for
// the banner that lets them stop...
func impersonatorOf(r *web.Request) (any, error) {
	id, ok := models.Impersonator(r)
	if !ok {
		return nil, nil
	}

	admin, err := model.Query[models.User]().Scope(models.WithoutTrashed).Find(r, id)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return map[string]any{"id": admin.ID, "name": admin.Name}, nil
}

func nonNil[T any](values []T) []T {
	if values == nil {
		return []T{}
	}

	return values
}
