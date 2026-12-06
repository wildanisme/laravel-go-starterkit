package models

import "go.laravel.com/model"

func WithoutTrashed[M any](q *model.Builder[M]) *model.Builder[M] {
	return q.WhereNull("deleted_at")
}

func OnlyTrashed[M any](q *model.Builder[M]) *model.Builder[M] {
	return q.WhereNotNull("deleted_at")
}
