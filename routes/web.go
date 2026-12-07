package routes

import (
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/auditlogs"
	"app/handlers/dashboard"
	"app/handlers/files"
	"app/handlers/generalsettings"
	"app/handlers/home"
	"app/handlers/identitysettings"
	"app/handlers/impersonations"
	"app/handlers/languages"
	"app/handlers/locale"
	"app/handlers/media"
	"app/handlers/mediachoices"
	"app/handlers/menupositions"
	"app/handlers/menus"
	"app/handlers/othersessions"
	"app/handlers/passwordresetlinks"
	"app/handlers/passwordresets"
	"app/handlers/passwords"
	"app/handlers/permissions"
	"app/handlers/profile"
	"app/handlers/publicmenu"
	"app/handlers/registrations"
	"app/handlers/robots"
	"app/handlers/roles"
	"app/handlers/sessions"
	"app/handlers/sitemap"
	"app/handlers/sitesettings"
	"app/handlers/socialsettings"
	"app/handlers/storagesettings"
	"app/handlers/translationexports"
	"app/handlers/translationimports"
	"app/handlers/translations"
	"app/handlers/trashedmenus"
	"app/handlers/trashedusers"
	"app/handlers/users"
	appmiddleware "app/middleware"
)

// AdminPrefix is where the admin panel and its sign-in pages live; menu
// paths are stored relative to it...
const AdminPrefix = "/administrator"

func Web(route *routing.Router, cfg *config.Config) {
	// The public site. middleware.LocalePrefix serves each page under /<code>
	// too, in that language.
	route.Middleware(appmiddleware.PublicLocale{}).Group(func(route *routing.Router) {
		route.Get("/", home.Show).Name("home")
	})

	route.Get("/robots.txt", robots.Show(AdminPrefix)).Name("robots")
	route.Get("/sitemap.xml", sitemap.Show).Name("sitemap")
	route.Get("/files/{media}/{name}", files.Show).Name("files.show")

	route.Redirect(AdminPrefix, AdminPrefix+"/dashboard")

	route.Prefix(AdminPrefix).Middleware(appmiddleware.ClientRendered{}).Group(func(route *routing.Router) {
		route.Put("/locale", locale.Update).Name("locale.update").
			Middleware(middleware.ThrottlePerMinute(30).WithBucket("locale"))

		route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
			route.Get("/login", sessions.Create).Name("login")
			route.Post("/login", sessions.Store)

			route.Get("/register", registrations.Create).Name("register")
			route.Post("/register", registrations.Store).Middleware(middleware.ThrottlePerMinute(5).WithBucket("register"))

			route.Get("/forgot-password", passwordresetlinks.Create).Name("password.request")
			route.Post("/forgot-password", passwordresetlinks.Store).
				Middleware(middleware.ThrottlePerMinute(5).WithBucket("password-reset-links"))

			route.Get("/reset-password/{token}", passwordresets.Create).Name("password.reset")
			route.Post("/reset-password", passwordresets.Store).
				Middleware(middleware.ThrottlePerMinute(5).WithBucket("password-resets"))
		})

		route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
			route.Get("/dashboard", dashboard.Show).Name("dashboard")
			route.Delete("/logout", sessions.Destroy).Name("logout")

			route.Get("/profile", profile.Edit).Name("profile.edit")
			route.Put("/profile", profile.Update).Name("profile.update")
			route.Delete("/profile", profile.Destroy).Name("profile.destroy").Middleware(appmiddleware.NotImpersonating{})
			route.Put("/profile/password", passwords.Update).Name("password.update").
				Middleware(appmiddleware.NotImpersonating{}, middleware.ThrottlePerMinute(6).WithBucket("password-updates"))
			route.Delete("/profile/other-sessions", othersessions.Destroy).Name("other-sessions.destroy").
				Middleware(appmiddleware.NotImpersonating{}, middleware.ThrottlePerMinute(6).WithBucket("other-sessions"))

			route.Get("/users", users.Index).Name("users.index").Middleware(appmiddleware.Can("users.view"))
			route.Get("/users/create", users.Create).Name("users.create").Middleware(appmiddleware.Can("users.create"))
			route.Post("/users", users.Store).Name("users.store").Middleware(appmiddleware.Can("users.create"))
			route.Get("/users/{user}/edit", users.Edit).Name("users.edit").Middleware(appmiddleware.Can("users.update"))
			route.Put("/users/{user}", users.Update).Name("users.update").Middleware(appmiddleware.Can("users.update"))
			route.Delete("/users/{user}", users.Destroy).Name("users.destroy").Middleware(appmiddleware.Can("users.soft-delete"))
			route.Put("/trashed-users/{user}", trashedusers.Update).Name("trashed-users.update").Middleware(appmiddleware.Can("users.restore"))
			route.Delete("/trashed-users/{user}", trashedusers.Destroy).Name("trashed-users.destroy").Middleware(appmiddleware.Can("users.delete"))

			route.Post("/users/{user}/impersonation", impersonations.Store).Name("impersonations.store")
			route.Delete("/impersonation", impersonations.Destroy).Name("impersonations.destroy")

			route.Get("/site-settings", sitesettings.Index).Name("site-settings.index").Middleware(appmiddleware.Can("site-settings.view"))
			route.Get("/site-settings/general", generalsettings.Edit).Name("site-settings.general.edit").Middleware(appmiddleware.Can("site-settings.view"))
			route.Put("/site-settings/general", generalsettings.Update).Name("site-settings.general.update").Middleware(appmiddleware.Can("site-settings.general"))
			route.Get("/site-settings/identity", identitysettings.Edit).Name("site-settings.identity.edit").Middleware(appmiddleware.Can("site-settings.view"))
			route.Put("/site-settings/identity", identitysettings.Update).Name("site-settings.identity.update").Middleware(appmiddleware.Can("site-settings.identity"))
			route.Get("/site-settings/social", socialsettings.Edit).Name("site-settings.social.edit").Middleware(appmiddleware.Can("site-settings.view"))
			route.Put("/site-settings/social", socialsettings.Update).Name("site-settings.social.update").Middleware(appmiddleware.Can("site-settings.social"))
			route.Get("/media-choices", mediachoices.Index).Name("media-choices.index").Middleware(appmiddleware.Can("media.view"))
			route.Get("/media", media.Index).Name("media.index").Middleware(appmiddleware.Can("media.view"))
			route.Post("/media", media.Store).Name("media.store").Middleware(appmiddleware.Can("media.upload"))
			route.Put("/media/{media}", media.Update).Name("media.update").Middleware(appmiddleware.Can("media.update"))
			route.Delete("/media/{media}", media.Destroy).Name("media.destroy").Middleware(appmiddleware.Can("media.delete"))
			route.Get("/public-menu", publicmenu.Index).Name("public-menu.index").Middleware(appmiddleware.Can("public-menu.view"))
			route.Get("/public-menu/create", publicmenu.Create).Name("public-menu.create").Middleware(appmiddleware.Can("public-menu.create"))
			route.Post("/public-menu", publicmenu.Store).Name("public-menu.store").Middleware(appmiddleware.Can("public-menu.create"))
			route.Get("/public-menu/{item}/edit", publicmenu.Edit).Name("public-menu.edit").Middleware(appmiddleware.Can("public-menu.update"))
			route.Put("/public-menu/{item}", publicmenu.Update).Name("public-menu.update").Middleware(appmiddleware.Can("public-menu.update"))
			route.Delete("/public-menu/{item}", publicmenu.Destroy).Name("public-menu.destroy").Middleware(appmiddleware.Can("public-menu.delete"))
			route.Get("/site-settings/storage", storagesettings.Edit).Name("site-settings.storage.edit").Middleware(appmiddleware.Can("site-settings.view"))
			route.Put("/site-settings/storage", storagesettings.Update).Name("site-settings.storage.update").Middleware(appmiddleware.Can("site-settings.storage"))
			route.Delete("/site-settings/storage", storagesettings.Destroy).Name("site-settings.storage.destroy").Middleware(appmiddleware.Can("site-settings.storage"))

			route.Get("/languages", languages.Index).Name("languages.index").Middleware(appmiddleware.Can("languages.view"))
			route.Get("/languages/create", languages.Create).Name("languages.create").Middleware(appmiddleware.Can("languages.create"))
			route.Post("/languages", languages.Store).Name("languages.store").Middleware(appmiddleware.Can("languages.create"))
			route.Get("/languages/{language}/edit", languages.Edit).Name("languages.edit").Middleware(appmiddleware.Can("languages.update"))
			route.Put("/languages/{language}", languages.Update).Name("languages.update").Middleware(appmiddleware.Can("languages.update"))
			route.Delete("/languages/{language}", languages.Destroy).Name("languages.destroy").Middleware(appmiddleware.Can("languages.delete"))

			route.Get("/translations", translations.Index).Name("translations.index").Middleware(appmiddleware.Can("translations.view"))
			route.Put("/translations", translations.Update).Name("translations.update").Middleware(appmiddleware.Can("translations.update"))
			route.Delete("/translations/{translation}", translations.Destroy).Name("translations.destroy").Middleware(appmiddleware.Can("translations.update"))
			route.Get("/translation-exports/{locale}", translationexports.Show).Name("translation-exports.show").Middleware(appmiddleware.Can("translations.view"))
			route.Post("/translation-imports", translationimports.Store).Name("translation-imports.store").Middleware(appmiddleware.Can("translations.update"))

			route.Get("/roles", roles.Index).Name("roles.index").Middleware(appmiddleware.Can("roles.view"))
			route.Get("/roles/create", roles.Create).Name("roles.create").Middleware(appmiddleware.Can("roles.create"))
			route.Post("/roles", roles.Store).Name("roles.store").Middleware(appmiddleware.Can("roles.create"))
			route.Get("/roles/{role}/edit", roles.Edit).Name("roles.edit").Middleware(appmiddleware.Can("roles.update"))
			route.Put("/roles/{role}", roles.Update).Name("roles.update").Middleware(appmiddleware.Can("roles.update"))
			route.Delete("/roles/{role}", roles.Destroy).Name("roles.destroy").Middleware(appmiddleware.Can("roles.delete"))

			route.Get("/menus", menus.Index).Name("menus.index").Middleware(appmiddleware.Can("menus.view"))
			route.Get("/menus/create", menus.Create).Name("menus.create").Middleware(appmiddleware.Can("menus.create"))
			route.Post("/menus", menus.Store).Name("menus.store").Middleware(appmiddleware.Can("menus.create"))
			route.Get("/menus/{menu}/edit", menus.Edit).Name("menus.edit").Middleware(appmiddleware.Can("menus.update"))
			route.Put("/menus/{menu}", menus.Update).Name("menus.update").Middleware(appmiddleware.Can("menus.update"))
			route.Delete("/menus/{menu}", menus.Destroy).Name("menus.destroy").Middleware(appmiddleware.Can("menus.soft-delete"))
			route.Put("/menus/{menu}/position", menupositions.Update).Name("menu-positions.update").Middleware(appmiddleware.Can("menus.update"))
			route.Put("/trashed-menus/{menu}", trashedmenus.Update).Name("trashed-menus.update").Middleware(appmiddleware.Can("menus.restore"))
			route.Delete("/trashed-menus/{menu}", trashedmenus.Destroy).Name("trashed-menus.destroy").Middleware(appmiddleware.Can("menus.delete"))

			route.Get("/permissions", permissions.Index).Name("permissions.index").Middleware(appmiddleware.Can("permissions.view"))
			route.Get("/permissions/create", permissions.Create).Name("permissions.create").Middleware(appmiddleware.Can("permissions.create"))
			route.Post("/permissions", permissions.Store).Name("permissions.store").Middleware(appmiddleware.Can("permissions.create"))
			route.Get("/permissions/{permission}/edit", permissions.Edit).Name("permissions.edit").Middleware(appmiddleware.Can("permissions.update"))
			route.Put("/permissions/{permission}", permissions.Update).Name("permissions.update").Middleware(appmiddleware.Can("permissions.update"))
			route.Delete("/permissions/{permission}", permissions.Destroy).Name("permissions.destroy").Middleware(appmiddleware.Can("permissions.delete"))

			route.Get("/audit-logs", auditlogs.Index).Name("audit-logs.index").Middleware(appmiddleware.Can("audit-logs.view"))
			route.Get("/audit-logs/{auditLog}", auditlogs.Show).Name("audit-logs.show").Middleware(appmiddleware.Can("audit-logs.view"))
		})
	})

	// A missing public page keeps the site's header, navigation, and footer.
	route.Fallback(func(r *web.Request) *web.Response {
		if strings.HasPrefix(r.URL.Path, AdminPrefix) {
			return web.Abort(http.StatusNotFound)
		}

		return home.NotFound(r)
	})
}
