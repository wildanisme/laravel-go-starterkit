package actions

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

// MinAdminPassword is longer than the sign-up minimum because this account
// holds every permission...
const MinAdminPassword = 12

var ErrAdminExists = errors.New("an account with that email already exists")

func ValidateAdminEmail(email string) error {
	if _, err := mail.ParseAddress(email); err != nil {
		return errors.New("enter a valid email address")
	}

	return nil
}

func ValidateAdminPassword(password string) error {
	if len([]rune(password)) < MinAdminPassword {
		return fmt.Errorf("use at least %d characters", MinAdminPassword)
	}
	if len(password) > 72 {
		return errors.New("use at most 72 bytes")
	}

	return nil
}

// CreateSuperAdmin creates an active, verified account holding the
// super-admin role. It never changes an account that already exists.
func CreateSuperAdmin(ctx context.Context, name, email, password string) (models.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if err := ValidateAdminEmail(email); err != nil {
		return models.User{}, err
	}
	if err := ValidateAdminPassword(password); err != nil {
		return models.User{}, err
	}

	exists, err := model.Query[models.User]().WhereEq("email", email).Exists(ctx)
	if err != nil {
		return models.User{}, err
	}
	if exists {
		return models.User{}, ErrAdminExists
	}

	role, err := model.Query[models.Role]().WhereEq("name", models.SuperAdminRole).First(ctx)
	if err != nil {
		return models.User{}, fmt.Errorf("find the super-admin role (run db:seed roles first): %w", err)
	}

	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return models.User{}, err
	}

	now := date.Now(ctx)
	user := models.User{Name: name, Email: email, Password: hashed, EmailVerifiedAt: &now}

	return user, CreateUser(ctx, &user, []int64{role.ID})
}
