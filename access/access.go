// Package access holds route middleware that gate whole groups of pages by role.
package access

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
)

// ManageInventory lets only administrators and managers through.
type ManageInventory struct{}

func (ManageInventory) Handle(r *web.Request, next web.Next) *web.Response {
	if err := auth.Authorize(r, models.ManageInventory()); err != nil {
		return web.Fail(err)
	}

	return next(r)
}

// ManageUsers lets only administrators through.
type ManageUsers struct{}

func (ManageUsers) Handle(r *web.Request, next web.Next) *web.Response {
	if err := auth.Authorize(r, models.ManageUsers()); err != nil {
		return web.Fail(err)
	}

	return next(r)
}
