package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/mail"

	"app/i18n"
)

type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	IsActive        *bool      `json:"is_active" db:",default"`
	Locale          *string    `json:"locale"`
	CreatedBy       *int64     `json:"created_by"`
	UpdatedBy       *int64     `json:"updated_by"`
	DeletedBy       *int64     `json:"deleted_by"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	DeletedAt       *time.Time `json:"deleted_at"`

	Roles []Role `json:"roles,omitzero" model:"belongs_to_many"`
}

func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: u.Email}
}

func (u User) Active() bool {
	return u.IsActive == nil || *u.IsActive
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

func (u *User) Creating(ctx context.Context) error {
	blameCreate(ctx, &u.CreatedBy, &u.UpdatedBy)

	return nil
}

func (u *User) Updating(ctx context.Context, values db.Values) error {
	blameUpdate(ctx, values)

	return nil
}

// ManageUser lets a user manage another account only when their own roles
// grant everything the other account's roles do, so editing a user's email,
// password or roles can never reach further than the editor already can.
// Super-admin accounts stay with super-admins, and your own account is
// changed from your profile, where the current password is asked for...
func ManageUser(target *User) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if target.ID == user.ID {
			return auth.Deny(i18n.T(ctx, "Change your own account from your profile."))
		}

		access, err := AccessFor(ctx, user.ID)
		if err != nil {
			return err
		}
		if access.IsSuperAdmin() {
			return nil
		}

		targetAccess, err := AccessFor(ctx, target.ID)
		if err != nil {
			return err
		}
		if targetAccess.IsSuperAdmin() {
			return auth.Deny(i18n.T(ctx, "Only super admins can change a super admin account."))
		}

		held, err := GrantedPermissions(ctx, user.ID)
		if err != nil {
			return err
		}
		wanted, err := GrantedPermissions(ctx, target.ID)
		if err != nil {
			return err
		}
		if !Covers(held, wanted) {
			return auth.Deny(i18n.T(ctx, "You can only manage accounts whose access you also have."))
		}

		return nil
	}
}

// Impersonate lets super-admins sign in as an active account that is not
// their own and not another super-admin's. A super-admin already holds every
// permission, so impersonating can never widen what they may do...
func Impersonate(target *User) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		access, err := AccessFor(ctx, user.ID)
		if err != nil {
			return err
		}
		if !access.IsSuperAdmin() {
			return auth.Deny(i18n.T(ctx, "Only super admins can impersonate users."))
		}
		if target.ID == user.ID {
			return auth.Deny(i18n.T(ctx, "You can't impersonate yourself."))
		}
		if !target.Active() {
			return auth.Deny(i18n.T(ctx, "Inactive users can't be impersonated."))
		}

		targetAccess, err := AccessFor(ctx, target.ID)
		if err != nil {
			return err
		}
		if targetAccess.IsSuperAdmin() {
			return auth.Deny(i18n.T(ctx, "Super admins can't be impersonated."))
		}

		return nil
	}
}
