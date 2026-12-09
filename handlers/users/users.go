package users

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type NewUser struct {
	Name     string      `json:"name"`
	Email    string      `json:"email" transform:"lowercase"`
	Role     models.Role `json:"role"`
	Password string      `json:"password"`
}

func (f *NewUser) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]()),
		rule.Field(&f.Role, rule.Required, rule.In(models.Roles...)),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

type EditUser struct {
	Name     string      `json:"name"`
	Email    string      `json:"email" transform:"lowercase"`
	Role     models.Role `json:"role"`
	Password *string     `json:"password"`
}

func (f *EditUser) Rules(r *web.Request) (validation.Rules, error) {
	id, err := r.PathInt("user")
	if err != nil {
		return validation.Rules{}, err
	}

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]().Ignore(id)),
		rule.Field(&f.Role, rule.Required, rule.In(models.Roles...)),
		rule.Field(&f.Password, rule.Min(8), hash.Password, rule.Confirmed),
	), nil
}

func Index(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().OrderBy("name").OrderBy("id").Paginate(r, r.Page(25))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Users/Index", inertia.Props{"users": users})
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Users/Form", inertia.Props{"user": nil, "roles": models.Roles})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewUser]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{Name: form.Name, Email: form.Email, Role: form.Role, Password: hashed}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	if err := actions.Log(r, models.CurrentUser(r), "user.created", "user", user.ID, "Added user %s as %s", user.Email, user.Role); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "User added.")

	return web.RedirectRoute("users.index")
}

func Edit(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Users/Form", inertia.Props{"user": user, "roles": models.Roles})
}

func Update(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[EditUser]()
	if err != nil {
		return web.Fail(err)
	}

	current := models.CurrentUser(r)
	if current.ID == user.ID && form.Role != models.RoleAdmin {
		return web.Invalid("role", "You can't remove your own administrator role.")
	}

	values := db.Values{"name": form.Name, "email": form.Email, "role": form.Role}
	if form.Password != nil {
		hashed, err := hash.Make(r, *form.Password)
		if err != nil {
			return web.Fail(err)
		}
		values["password"] = hashed
	}

	if err := model.Update(r, &user, values); err != nil {
		return web.Fail(err)
	}

	if err := actions.Log(r, current, "user.updated", "user", user.ID, "Updated user %s (%s)", user.Email, user.Role); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "User updated.")

	return web.RedirectRoute("users.index")
}

func Destroy(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.DeleteUser(&user)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &user); err != nil {
		return web.Fail(err)
	}

	if err := actions.Log(r, models.CurrentUser(r), "user.deleted", "user", user.ID, "Removed user %s", user.Email); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "User removed.")

	return web.RedirectRoute("users.index")
}
