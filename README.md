# Laravel for Go Starter Kit

An admin starter kit built on [Laravel for Go](https://laravel.com/go/docs), with an Inertia + Vue 3 + TypeScript + Tailwind frontend and PostgreSQL.

## Features

- **Admin under `/administrator`**: the panel and its sign-in pages live at `/administrator/...` (`/administrator` itself opens the dashboard); the public site lives at `/`.
- **Authentication**: login with remember me, registration (off unless switched on), forgot and reset password, and rate limiting on every sensitive form; login is limited per account (5 a minute) and per IP address (20 a minute). Inactive or trashed accounts cannot log in.
- **Menu-bound permissions**: every permission belongs to a page menu and is named `<menu-key>.<action>`, such as `users.view` or `users.soft-delete`. Deactivating or trashing a menu (or its group) revokes its permissions everywhere.
- **Groups and pages**: a menu is either a *group* (no path, holds pages, owns no permissions) or a *page* (has a path, owns permissions). A group shows in the sidebar, and counts as selected in the role matrix, whenever at least one of its pages does.
- **Roles**: assign permissions to roles with a menu × action matrix. `super-admin` always has every permission, and new registrations get the `user` role.
- **Dynamic sidebar**: built from the menus table and filtered by `<key>.view`, shown as a tree whose groups open and close. Groups only show when at least one child is visible. The sidebar folds to an icon rail (header button or Ctrl/Cmd+B) and becomes a drawer on narrow screens; both choices are remembered per browser.
- **Admin CRUD**: Users (soft delete, trash, restore), Roles (permission matrix grouped by menu group), Menus (tree, reordering, soft delete), Permissions (pick a page menu, then an action), and a read-only Audit Log browser with a before/after diff.
- **Audit log**: every create, update, trash, restore, and delete on users, roles, menus, and permissions is recorded with the acting user, IP address, and user agent. Logins, failed logins (the email tried and why, never the password), logouts, password changes and resets, and role/permission syncs are recorded too. Passwords and tokens are never stored.
- **Impersonation**: a super-admin can sign in as any active user who isn't a super-admin, to see the panel exactly as they do, and stop from a bar shown on every page. It's a rule in code rather than a permission, so no other role can be granted it. While impersonating, changing the password, logging out other devices and deleting the account are blocked; logging out returns the session to the super-admin first. Every audit entry made meanwhile names the super-admin in `impersonator_id`.
- **Security headers**: every response carries a Content-Security-Policy that runs only scripts with that response's nonce (`middleware/security.go`), plus `Referrer-Policy`, `Permissions-Policy`, and, in production, `Strict-Transport-Security`. Fonts are bundled from `@fontsource-variable`, so pages load nothing from other origins. A script you add to `resources/views/app.html` needs `nonce="{{cspNonce}}"`.
- **Blameable**: `created_by`, `updated_by`, and `deleted_by` are filled automatically from the logged-in user (during an impersonation, the impersonated user; the audit log carries the super-admin).
- **Profile**: edit name and email, change password, log out other devices, delete your own account, and switch between light, dark, and system themes.
- **Languages**: the panel ships in Indonesian (the default) and English. Visitors switch from the header or the sign-in pages, users from their profile too, and admins add languages, edit any translation, and export or import them as JSON. Emails go out in the recipient's language. See [Languages and translations](#languages-and-translations).
- **Public site**: a server-rendered front page with the site's header, navigation, and footer; each language at its own address (`/`, `/en`); a navigation menu admins build; canonical, hreflang, and Open Graph tags; `robots.txt` and `sitemap.xml`; and a 404 page in the site's layout. See [Public site](#public-site).
- **Media library**: upload many files at once to the server or an S3-compatible bucket, browse and search them, describe images per language, link to files with addresses that never expire, pick files from other forms, and move existing files between the server and the bucket. See [Media library](#media-library).
- **Site settings**: the site's name, tagline, description and contact details (per language), its logos, favicon and brand colour, its social accounts, and where uploads are stored: on the server, or in any S3-compatible bucket. Each section has its own permission. See [Site settings](#site-settings).
- **Console theme**: a restrained admin look (Host Grotesk text, Atkinson Hyperlegible Mono for values the system wrote such as permission names, paths, timestamps and IPs) with a light "paper" and dark "graphite" colourway. All colours and fonts are tokens in `resources/css/tokens.css`.

## Requirements

- Go 1.27+
- Node.js 22.18+ (or 24.11+)
- PostgreSQL 14+

## Installation

```bash
cp .env.example .env
```

Point `DATABASE_URL` at your PostgreSQL database. Put the password in the URL, since Laravel for Go only reads `DATABASE_URL`:

```dotenv
DATABASE_URL=postgres://postgres:secret@127.0.0.1/larago
```

URL-encode special characters in the password (for example, `@` becomes `%40`).

Then install dependencies, generate a key, and set up the database:

```bash
go mod download
npm install
go run . key:generate
go run . migrate
go run . db:seed
```

Start the app, queue worker, and Vite together:

```bash
npm run dev
```

Open <http://localhost:8000/administrator> and log in with a default account below.

You can use `laravel <command>` instead of `go run . <command>` if the `laravel` CLI is installed.

### Configuration

| Variable | Default | Effect |
| --- | --- | --- |
| `REGISTRATION_ENABLED` | `false` | When `true`, visitors may sign up at `/administrator/register` and get the default role. Off, that page answers 404 and the sign-up links disappear; admins add users from the Users page. |

The admin path itself is `routes.AdminPrefix` in `routes/web.go`. Menu paths are stored relative to it (`/users`, not `/administrator/users`), so changing the prefix needs no data migration.

## Default accounts

Outside production, the seeders create these accounts for development:

| Email | Password | Role |
| --- | --- | --- |
| `admin@example.com` | `password` | super-admin |
| `test@example.com` | `password` | user |

Outside production, the `demo` seeder also adds 20 users (`demo01@demo.test` … `demo20@demo.test`, every fifth one inactive) so you have data to page through. Running it again adds nothing.

**Production never gets these accounts.** There, `db:seed` creates only the super-admin named by `ADMIN_EMAIL` and `ADMIN_PASSWORD` (if set), or you create one yourself:

```bash
go run . admin:create        # asks for the name, email, and password (12+ characters)
go run . admin:create -n     # unattended, from ADMIN_NAME, ADMIN_EMAIL, and ADMIN_PASSWORD
```

It never changes an existing account. Remove `ADMIN_PASSWORD` from the environment once the account exists.

Seeders are safe to run more than once: they only add menus, permissions, roles, and users that are missing, and never overwrite changes you made in the UI.

## Default roles

| Role | Access |
| --- | --- |
| `super-admin` | Everything, including menus added later. Cannot be edited or deleted. |
| `admin` | Every permission except menu and permission management (`menus.*`, `permissions.*`). |
| `user` | `dashboard.view`. Given to new registrations. Can be edited but not renamed or deleted. |

Some guards stop admins from locking themselves out or escalating their access:

- Only super-admins can grant the super-admin role or edit a super-admin's account.
- Non-super-admins can only put permissions they hold themselves into a role.
- You cannot deactivate or trash your own account, and the last active super-admin cannot lose the role.
- The Menus menu cannot be deactivated or trashed.

## Adding a new page with its own permissions

Say you want a **Reports** page that only some roles can see or export.

**1. Register the menu and its permissions.** In the UI:

- At **Access Control → Menus**, create the page: key `reports`, path `/reports` (relative to `/administrator`), and optionally a group such as Administration. Leave "Create the `reports.view` permission" checked.
- At **Access Control → Permissions**, add the other actions: pick the Reports menu and enter `export`. That creates `reports.export`.

Or add it to `defaultMenus` in `database/seeders/menus.go` so every environment gets it:

```go
{key: "reports", title: "Reports", icon: "BarChart3", path: "/reports", actions: []string{"view", "export"}},
```

Then run `go run . db:seed menus`, or just `go run . db:seed`. The seeder only adds missing menus and permissions.

A menu's key, and a permission's menu and action, can't change after they're created, since route guards check the resulting names. Only titles and labels are editable.

**2. Add the handler and routes** inside the `auth.Authenticate` group in `routes/web.go`, which already sits under the `/administrator` prefix. Protect each route with the permission it needs:

```go
route.Get("/reports", reports.Index).Name("reports.index").
    Middleware(appmiddleware.Can("reports.view"))
route.Post("/report-exports", reportexports.Store).Name("report-exports.store").
    Middleware(appmiddleware.Can("reports.export"))
```

Inside a handler, check a permission with `auth.Authorize(r, models.HasPermission("reports.export"))`, or read the cached list with `models.CurrentAccess(r)`.

**3. Add the page** at `resources/js/pages/reports/Index.vue` using `AppLayout`. Hide buttons the user can't use:

```vue
<script setup lang="ts">
import { useCan } from '@/composables/useCan';

const can = useCan();
</script>

<template>
    <Button v-if="can('reports.export')">Export</Button>
</template>
```

**4. Grant it** to roles at **Access Control → Roles**. The Reports link appears in the sidebar for everyone whose role has `reports.view`, and its group appears with it.

Icons come from [lucide](https://lucide.dev). To offer a new one in the menu form, add it to `navIcons` in `resources/js/components/NavIcon.vue`.

## Auditing a new model

Add blameable columns (`created_by`, `updated_by`, and optionally `deleted_by`) in a migration, call `blameCreate` and `blameUpdate` from the model's `Creating` and `Updating` hooks as `models/menu.go` does, and register the model in `listeners/listeners.go`:

```go
audited[models.Report]("reports"),
```

For events that aren't model changes, call `audit.Record(ctx, audit.Entry{Event: "exported", Type: "reports", ID: &report.ID})`.

## Languages and translations

Text is written in English in the code and looked up, as is, in the dictionaries in `resources/lang/<code>.json`. Each dictionary has four groups:

| Group | Holds | Written as |
| --- | --- | --- |
| `ui` | Text the Vue pages show | `t('Save')`, `t('Welcome back, :name', { name })` |
| `messages` | Toasts, page titles, errors handlers report, emails, a rule's own `Message` | `i18n.T(r, "User created.")`, `i18n.T(r, "Edit :name", i18n.Args{"name": user.Name})` |
| `validation` | The framework's validation messages, translated on their way out | nothing to write |
| `attributes` | Field names inside validation messages | the field's name, or its `.Label("roles")` |

`go test ./i18n` fails when a `t('...')`, `i18n.T(ctx, "...")`, `.Message("...")`, or `.Label("...")` has no Indonesian translation, or when a translation is no longer used, so add both sides in the same change. Write whole sentences with placeholders rather than gluing pieces together, since word order differs between languages.

**Which language a request uses**: the logged-in user's choice, then the `locale` cookie the switcher sets (the other way round while impersonating, so a super-admin keeps their own language), then the browser's `Accept-Language`, then the default. Only active languages count. Emails use the recipient's saved choice or the default, never the sender's: build them with `mails.For(ctx, user)` and translate when queuing.

**From the panel** (Settings):

- **Languages** adds, orders, switches on and off, and deletes languages. One is always the default and stays active; it moves by making another language the default.
- **Translations** edits any text per language and group, with filters for missing and edited ones. An edit replaces the shipped text until it's reset, must keep the source's placeholders, is audited, and reaches every server on its next request. **Export JSON** downloads a language in the dictionary format; **Import JSON** reads one back, skipping texts the application doesn't have or whose placeholders don't match.

To ship a new language with the code, export it after translating it in the panel and save the file as `resources/lang/<code>.json`.

**Content an admin writes** is translated beside its column: add a JSONB `<field>_translations` column with `db.JSON[i18n.Translations]`, collect the form's inputs with `i18n.Collect`, and show it with `translations.V.In(ctx, field)`, which falls back to the column itself. Menu titles work this way (`models.Menu.Localize`), and the `TranslationFields` component renders one input per active language. Localize only what a page displays, never a model an edit form will send back.

After pulling these changes into an existing database, run `go run . migrate` and `go run . db:seed`.

## Site settings

**Settings → Site settings** groups what describes the site into sections. `site-settings.view` opens the page and shows every section; changing one takes that section's own permission, `site-settings.general`, `.identity`, `.social` or `.storage`, so an editor can keep the name current without reaching the storage keys.

| Section | Holds | Used by |
| --- | --- | --- |
| General | Name, tagline and description, each per language; contact email, phone and address | The sidebar, sign-in pages, browser tabs (`Page · Name`), and emails. Until it's set, the app goes by `APP_NAME`. |
| Identity | Logo for light backgrounds, an optional one for dark, favicon (PNG or ICO), all picked from the media library; brand colour | The sidebar and sign-in pages, the favicon and `theme-color`, and the accent colour of buttons, links and focus rings. SVG isn't accepted, since an SVG served from the site's own address can run scripts. |
| Social media | A link per network the site uses | Public pages |
| Storage | An S3-compatible bucket | Where new uploads go |

**Storage.** With no bucket, uploads go to the `public` disk on the server (`storage/app/public`, served at `/storage`). Connect any S3-compatible service, such as Amazon S3, MinIO, Cloudflare R2, DigitalOcean Spaces or Wasabi, with its endpoint (blank for Amazon S3), region (`auto` for R2), bucket, access and secret keys, path-style addresses (MinIO needs them), an optional public URL such as a CDN, and whether the bucket is private. Saving writes, reads back and deletes a test file with those keys first, and refuses the settings, showing the provider's error, if any step fails, so uploads never start going somewhere they can't. The secret key is encrypted with `APP_KEY`, hidden in the audit log, and never sent to the browser; leave it blank to keep the saved one. Files in a private bucket are shown through links that expire after an hour.

Every stored file records the disk it went to, so files uploaded before a switch stay where they were and keep working. Stopping the bucket sends new uploads back to the server; files already in it stay there, reachable only while the bucket is connected.

**In code**, a section is a struct with a `Section()` name in `settings/`, saved as JSON in the `settings` table:

```go
general, err := actions.Settings[settings.General](ctx) // cached; reloaded on every server when saved
err = actions.SaveSettings(ctx, general)                // audited as settings.general

disk, name, err := actions.MediaDisk(ctx) // the disk new uploads go to, and its name to store with the file
url, err := actions.FileURL(ctx, name, path)
site, err := actions.SiteIdentity(ctx)   // name, logos, favicon and colour, in ctx's language
```

A section with secrets implements `settings.Redactor` to hide them from the audit log. To add a section, add its struct, a handler package beside `generalsettings`, a tab in `SettingsTabs.vue`, and its action to the `site-settings` menu in `database/seeders/menus.go`.

After pulling these changes into an existing database, run `go run . migrate` and `go run . db:seed menus`.

## Public site

Everything outside `/administrator` is the public site, built with `layouts/PublicLayout.vue`: the site's logo and name, its navigation and language links, and a footer with its description, contact details, and social accounts. `pages/public/Home.vue` is a starting point for each project's front page.

**Languages.** The default language is at `/`, every other active language under `/<code>`: `/en`, `/en/about`. The address alone decides, never the visitor's cookie or browser, so a link shows everyone the same page and each language can be indexed. `/<default>/...` redirects permanently to the unprefixed address, and a prefix that isn't an active language is a missing page. `middleware.LocalePrefix` takes the prefix off before routing, so **register each public page once**, inside the `PublicLocale` group in `routes/web.go`, and it answers in every language:

```go
route.Middleware(appmiddleware.PublicLocale{}).Group(func(route *routing.Router) {
	route.Get("/", home.Show).Name("home")
	route.Get("/about", about.Show).Name("about") // also /en/about
})
```

A public handler passes its props through `actions.PublicPage(r, props)`, which adds what the layout shows. In Vue, `usePublicUrl()('/about')` gives the link in the current language, and `PublicMenu` items do so on their own.

**Navigation.** **Website → Public menu** holds the header's links: a label per language, a path on the site (which follows the page's language) or an `https://` address elsewhere (opened in a new tab), one level of nesting, an order, and whether it shows. It takes the `public-menu.view`, `.create`, `.update`, and `.delete` permissions.

**Brand colour.** The colour from Identity is worked into an accent for each theme by `brand.From`: the hue stays, and the lightness moves only as far as needed to reach WCAG AA (4.5:1) against that theme's page, with the text on it chosen to read the same. It applies to the panel too.

**Search engines.** Every public page names its canonical address, its copies in each language (`hreflang`, plus `x-default`), and the site's description and logo for link previews; a handler may `head.Merge` its own title and description over them. `/robots.txt` keeps crawlers out of the panel and points at `/sitemap.xml`, or turns them all away outside production. The sitemap lists the front page and every page the public menu links to, in every language; add a project's own pages, such as each published document, in `actions.SitemapPaths`.

**Server-side rendering.** Public pages are rendered on the server when `INERTIA_SSR=true`, so visitors and crawlers get the full page before any script runs; the panel always renders in the browser. Build the SSR bundle and run its server beside the app:

```bash
npm run build:ssr
node bootstrap/ssr/app.js   # keep it running, like the app itself
```

If the SSR server is down, pages fall back to rendering in the browser. A page component used on the public site must not touch `window` or `document` while it renders; do that in `onMounted`.

A missing public page, `public/NotFound.vue`, keeps the site's layout and asks search engines not to index it; missing panel pages keep the panel's error page.

After pulling these changes into an existing database, run `go run . migrate` and `go run . db:seed menus`.

## Media library

**Website → Media** holds the files used across the site. Upload up to 20 at a time, from the button or by dropping them on the page: images (PNG, JPG, WebP, GIF, ICO), documents (PDF, Office and OpenDocument files, text, CSV), MP3, MP4, and ZIP, up to 20 MB each. Each file is checked by its content, not only its name; SVG and HTML are refused, since served from the site's own address they can run scripts. Pick a file to see its details, copy its link, give an image alternative text per language, or delete it, which removes it from storage too. A file the site uses as its logo or favicon can't be deleted until another is picked.

The permissions are `media.view`, `media.upload`, `media.update` (alternative text), and `media.delete`.

**Where files go.** New uploads go to the media disk: the bucket while one is connected in Site settings → Storage, otherwise the server's `public` disk, under `media/<year>/<month>/`. Each file records its disk, so switching storage never breaks files uploaded before. To move existing files:

```bash
go run . media:move --to=s3      # to the connected bucket
go run . media:move --to=local   # back to this server
```

Each file is copied before its original is removed, so a stopped run leaves every file reachable, and running it again carries on. The logos and favicon follow their files, and the run is recorded as one audit entry.

**Links.** A file on the server is shown by its public address; one in a private bucket by a signed link that expires within the hour. For content, use the file's lasting link, `/files/<id>/<name>` (what **Copy URL** gives): it redirects to wherever the file is now, with a fresh signed link for a private bucket, so it never breaks.

**In code:**

```go
media, err := actions.StoreMedia(ctx, upload)  // store an upload in the library
err = actions.MediaURLs(ctx, files)            // fill in URL and Link for display
err = actions.MoveMedia(ctx, &media, actions.BucketDisk)
```

In a form, `components/media/MediaPicker.vue` shows the chosen file and opens the library to pick another, upload included; `accept` narrows the types it offers, and the form sends the file's `id`. Its list comes from `GET /administrator/media-choices`, which takes `search`, `type` (`image`, `document`, `video`, `audio`) and `page`.

After pulling these changes into an existing database, run `go run . migrate` and `go run . db:seed menus`.

## Project layout

| Path | Contents |
| --- | --- |
| `actions/` | Domain operations shared by handlers and seeders: `CreateUser`, `SaveRole`, `CreatePermission`, `EnsureMenuPermissions`, `MoveMenu`, `Navigation`, `StartImpersonating`/`StopImpersonating`, soft delete and restore, `Settings`/`SaveSettings`, `MediaDisk`/`FileURL`, and `SiteIdentity`, `StoreMedia`/`MoveMedia`/`MediaURLs` |
| `audit/` | `audit.Record` and the middleware that captures IP address and user agent |
| `handlers/` | One package per resource. Restore and permanent delete live in the `trashed*` packages, menu reordering in `menupositions`, starting or stopping an impersonation in `impersonations`, switching language in `locale`, translation files in `translationexports` and `translationimports`, and each site settings section in `<section>settings` |
| `brand/` | Turns the brand colour into readable light and dark accents |
| `settings/` | The site settings sections (`General`, `Identity`, `Social`, `Storage`) and the cached store they're read from |
| `i18n/` | The translator (shipped dictionaries with edits laid over them), `T`, `Translations`, and the tests that keep the dictionaries complete |
| `mails/` | Emails, each written in its recipient's language |
| `middleware/` | `Can`, which guards routes by permission, and `NotImpersonating`, which keeps owner-only account actions out of an impersonated session |
| `models/` | Models, blameable hooks, soft delete scopes, and `Access` (roles and permissions, cached per request) |
| `listeners/` | Audit listeners for model events |
| `database/` | Migrations, seeders (`languages`, `menus`, `roles`, `users`, `demo`), and factories |
| `resources/js/` | Pages, layouts, UI components, and the `useI18n` (`t`), `useCan`, `useToasts`, `useAppearance`, `useSidebar`, and `admin()` (prefixes admin paths) composables |
| `resources/lang/` | The shipped dictionaries, one JSON file per language |
| `resources/css/` | `tokens.css` (Console theme tokens, both colourways), `base.css`, and `app.css` |
| `tests/feature/` | HTTP feature tests |

## Deploying to production

Set these before the first request reaches the server:

| Variable | Value | Why |
| --- | --- | --- |
| `APP_ENV` | `production` | Turns on host checking, HSTS, and keeps the development accounts out of `db:seed`. |
| `APP_DEBUG` | `false` | Error pages stop showing stack traces and configuration. |
| `APP_KEY` | from `go run . key:generate --show` | Encrypts sessions and cookies; keep it secret and stable. |
| `APP_URL` | `https://www.example.com` | Only this host (and its subdomains) is answered; reset links, canonical addresses, and the sitemap are built from it. |
| `INERTIA_SSR` | `true` | Public pages are rendered on the server, for visitors and search engines; run `node bootstrap/ssr/app.js` beside the app. |
| `SESSION_SECURE_COOKIE` | `true` | The session cookie is sent over HTTPS only. |
| `SESSION_ENCRYPT` | `true` | Session data is encrypted where it's stored. |
| `TRUSTED_PROXIES` | your load balancer's IPs or networks | Without it, every request seems to come from the proxy, so the login limit and the audit log can't tell visitors apart. Use `*` only when a single proxy you don't know the address of sits in front. |
| `REGISTRATION_ENABLED` | `false` (default) | Leave it off unless strangers should sign up. |
| `ADMIN_EMAIL`, `ADMIN_PASSWORD` | only for the first deploy | Lets `db:seed` or `admin:create -n` create the first super-admin; remove the password afterwards. |

Then:

```bash
go run . migrate --force
go run . db:seed --force       # menus and roles, plus the ADMIN_EMAIL super-admin if set
go run . admin:create          # or create the first super-admin by hand
npm ci && npm run build:ssr  # client assets and the SSR bundle
```

Serve the app over HTTPS only: production responses send `Strict-Transport-Security`, which tells browsers to refuse plain HTTP for a year.

## Development

```bash
go test ./...          # Go tests
go vet ./...           # Go vet
npm run types:check    # Vue/TypeScript type check
npm run check          # Lint and format check
npm run build          # Production assets
```

## License

MIT.
