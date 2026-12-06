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

// StopImpersonating signs the super-admin back in. It returns false when the
// super-admin's own account was trashed meanwhile, and the session is then
// logged out instead...
func StopImpersonating(r *web.Request) (bool, error) {
	adminID, ok := models.Impersonator(r)
	if !ok {
		return false, nil
	}
	target := models.CurrentUser(r)
	models.ForgetImpersonator(r)

	admin, err := model.Query[models.User]().Scope(models.WithoutTrashed).Find(r, adminID)
	if db.IsNotFound(err) {
		return false, auth.Logout(r)
	}
	if err != nil {
		return false, err
	}
	if err := auth.Login(r, &admin, false); err != nil {
		return false, err
	}

	return true, audit.Record(r, audit.Entry{Event: "impersonation-ended", Type: "users", ID: &target.ID, UserID: &admin.ID})
}
