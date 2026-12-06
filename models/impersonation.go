package models

import "go.laravel.com/web"

const impersonatorKey = "impersonator_id"

// Impersonator returns the ID of the super-admin signed in as someone else
// in this session.
func Impersonator(r *web.Request) (int64, bool) {
	return r.Session().Value[int64](impersonatorKey)
}

func RememberImpersonator(r *web.Request, id int64) {
	r.Session().Put(impersonatorKey, id)
}

func ForgetImpersonator(r *web.Request) {
	r.Session().Forget(impersonatorKey)
}
