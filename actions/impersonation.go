package actions

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/audit"
	"app/models"
)

const impersonatorKey = "impersonator_id"

// Impersonator returns the ID of the super-admin signed in as someone else
// in this session.
func Impersonator(r *web.Request) (int64, bool) {
	return r.Session().Value[int64](impersonatorKey)
}

func StartImpersonating(r *web.Request, target *models.User) error {
	admin := models.CurrentUser(r)

	if err := auth.Login(r, target, false); err != nil {
		return err
	}
	r.Session().Put(impersonatorKey, admin.ID)

	return audit.Record(r, audit.Entry{Event: "impersonation-started", Type: "users", ID: &target.ID, UserID: &admin.ID})
}

// StopImpersonating signs the super-admin back in. It returns false when the
// super-admin's own account was trashed meanwhile, and the session is then
// logged out instead...
func StopImpersonating(r *web.Request) (bool, error) {
	adminID, ok := Impersonator(r)
	if !ok {
		return false, nil
	}
	target := models.CurrentUser(r)
	r.Session().Forget(impersonatorKey)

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
