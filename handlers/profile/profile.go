package profile

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type UpdateProfile struct {
	Name  string `json:"name"`
	Email string `json:"email" transform:"lowercase"`
}

func (f *UpdateProfile) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]().Ignore(models.CurrentUser(r))),
	), nil
}

func Edit(r *web.Request) *web.Response {
	return inertia.Render("Settings/Profile")
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateProfile]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, models.CurrentUser(r), db.Values{"name": form.Name, "email": form.Email}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Profile updated.")

	return web.Back()
}
