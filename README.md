# Laravel for Go Starter Kit

An admin starter kit built on [Laravel for Go](https://laravel.com/go/docs), with an Inertia + Vue 3 + TypeScript + Tailwind frontend and PostgreSQL.

## Features

- **Authentication**: login with remember me, registration, forgot and reset password, and rate limiting on every sensitive form. Inactive or trashed accounts cannot log in.
- **Menu-bound permissions**: every permission belongs to a page menu and is named `<menu-key>.<action>`, such as `users.view` or `users.soft-delete`. Deactivating or trashing a menu (or its group) revokes its permissions everywhere.
- **Groups and pages**: a menu is either a *group* (no path, holds pages, owns no permissions) or a *page* (has a path, owns permissions). A group shows in the sidebar, and counts as selected in the role matrix, whenever at least one of its pages does.
- **Roles**: assign permissions to roles with a menu × action matrix. `super-admin` always has every permission, and new registrations get the `user` role.
- **Dynamic sidebar**: built from the menus table and filtered by `<key>.view`. Groups only show when at least one child is visible.
- **Admin CRUD**: Users (soft delete, trash, restore), Roles (permission matrix grouped by menu group), Menus (tree, reordering, soft delete), Permissions (pick a page menu, then an action), and a read-only Audit Log browser with a before/after diff.
- **Audit log**: every create, update, trash, restore, and delete on users, roles, menus, and permissions is recorded with the acting user, IP address, and user agent. Logins, logouts, password changes, and role/permission syncs are recorded too. Passwords and tokens are never stored.
- **Blameable**: `created_by`, `updated_by`, and `deleted_by` are filled automatically from the logged-in user.
- **Profile**: edit name and email, change password, log out other devices, delete your own account, and switch between light, dark, and system themes.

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

You can use `laravel <command>` instead of `go run . <command>` if the `laravel` CLI is installed.

## Default accounts

The seeders create these accounts. **Change or remove them before deploying.**

| Email | Password | Role |
| --- | --- | --- |
| `admin@example.com` | `password` | super-admin |
| `test@example.com` | `password` | user |

Outside production, the `demo` seeder also adds 20 users (`demo01@demo.test` … `demo20@demo.test`, every fifth one inactive) so you have data to page through. Running it again adds nothing.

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

- At **Access Control → Menus**, create the page: key `reports`, path `/reports`, and optionally a group such as Administration. Leave "Create the `reports.view` permission" checked.
- At **Access Control → Permissions**, add the other actions: pick the Reports menu and enter `export`. That creates `reports.export`.

Or add it to `defaultMenus` in `database/seeders/menus.go` so every environment gets it:

```go
{key: "reports", title: "Reports", icon: "BarChart3", path: "/reports", actions: []string{"view", "export"}},
```

Then run `go run . db:seed menus`, or just `go run . db:seed`. The seeder only adds missing menus and permissions.

A menu's key, and a permission's menu and action, can't change after they're created, since route guards check the resulting names. Only titles and labels are editable.

**2. Add the handler and routes.** Protect each route with the permission it needs:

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

## Project layout

| Path | Contents |
| --- | --- |
| `actions/` | Domain operations shared by handlers and seeders: `CreateUser`, `SaveRole`, `CreatePermission`, `EnsureMenuPermissions`, `MoveMenu`, `Navigation`, soft delete and restore |
| `audit/` | `audit.Record` and the middleware that captures IP address and user agent |
| `handlers/` | One package per resource. Restore and permanent delete live in the `trashed*` packages, and menu reordering in `menupositions` |
| `middleware/` | `Can`, which guards routes by permission |
| `models/` | Models, blameable hooks, soft delete scopes, and `Access` (roles and permissions, cached per request) |
| `listeners/` | Audit listeners for model events |
| `database/` | Migrations, seeders (`menus`, `roles`, `users`, `demo`), and factories |
| `resources/js/` | Pages, layouts, UI components, and the `useCan`, `useToasts`, and `useAppearance` composables |
| `tests/feature/` | HTTP feature tests |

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
