package actions

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/audit"
	"app/models"
)

func StartImpersonating(r *web.Request, target *models.User) error {
	admin := models.CurrentUser(r)

	if err := auth.Login(r, target, false); err != nil {
		return err
	}
	models.RememberImpersonator(r, admin.ID)

	return audit.Record(r, audit.Entry{Event: "impersonation-started", Type: "users", ID: &target.ID, UserID: &admin.ID})
}

// StopImpersonating signs the super-admin back in and returns them. It
// returns nil when the super-admin's own account was trashed meanwhile, and
// the session is then logged out instead...
func StopImpersonating(r *web.Request) (*models.User, error) {
	adminID, ok := models.Impersonator(r)
	if !ok {
		return nil, nil
	}
	target := models.CurrentUser(r)
	models.ForgetImpersonator(r)

	admin, err := model.Query[models.User]().Scope(models.WithoutTrashed).Find(r, adminID)
	if db.IsNotFound(err) {
		return nil, auth.Logout(r)
	}
	if err != nil {
		return nil, err
	}
	if err := auth.Login(r, &admin, false); err != nil {
		return nil, err
	}

	return &admin, audit.Record(r, audit.Entry{Event: "impersonation-ended", Type: "users", ID: &target.ID, UserID: &admin.ID})
}
