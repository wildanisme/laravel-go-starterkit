package commands

import (
	"context"

	"go.laravel.com/console"

	"app/actions"
	"app/services"
)

// CreateAdmin creates a super-admin. Its answers default to ADMIN_NAME,
// ADMIN_EMAIL and ADMIN_PASSWORD, so a deploy may run it with -n; the
// password is never taken as a flag, where shell history would keep it.
type CreateAdmin struct{}

func (*CreateAdmin) Name() string        { return "admin:create" }
func (*CreateAdmin) Description() string { return "Create a super-admin account" }

func (*CreateAdmin) Run(ctx context.Context, c *console.Console) error {
	defaults := services.From(ctx).FirstAdmin

	name, err := c.Ask(ctx, "Name", console.Default(defaults.Name), console.Required())
	if err != nil {
		return err
	}

	email, err := c.Ask(ctx, "Email address", console.Default(defaults.Email), console.Required(),
		console.Validate(actions.ValidateAdminEmail))
	if err != nil {
		return err
	}

	password, err := c.Secret(ctx, "Password", console.Default(defaults.Password), console.Required(),
		console.Hint("At least 12 characters."), console.Validate(actions.ValidateAdminPassword))
	if err != nil {
		return err
	}

	if _, err := actions.CreateSuperAdmin(ctx, name, email, password); err != nil {
		return err
	}

	c.Success("Super-admin " + email + " created.")

	return nil
}
