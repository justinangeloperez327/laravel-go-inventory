package activities

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	activities, err := model.Query[models.Activity]().With("user").OrderByDesc("id").Paginate(r, r.Page(40))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Activities/Index", inertia.Props{"activities": activities})
}
