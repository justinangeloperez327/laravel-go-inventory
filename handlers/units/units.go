package units

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type UnitForm struct {
	Name         string `json:"name"`
	Abbreviation string `json:"abbreviation"`
}

func (f *UnitForm) Rules(r *web.Request) (validation.Rules, error) {
	name := model.Unique[models.Unit]("name")
	abbreviation := model.Unique[models.Unit]("abbreviation")
	if id, err := r.PathInt("unit"); err == nil {
		name = name.Ignore(id)
		abbreviation = abbreviation.Ignore(id)
	}

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255), name),
		rule.Field(&f.Abbreviation, rule.Required, rule.Max(20), abbreviation),
	), nil
}

func Index(r *web.Request) *web.Response {
	units, err := model.Query[models.Unit]().WithCount("products").OrderBy("name").OrderBy("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Units/Index", inertia.Props{"units": units})
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Units/Form", inertia.Props{"unit": nil})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[UnitForm]()
	if err != nil {
		return web.Fail(err)
	}

	unit := models.Unit{Name: form.Name, Abbreviation: form.Abbreviation}
	if err := model.Create(r, &unit); err != nil {
		return web.Fail(err)
	}

	if err := actions.Log(r, models.CurrentUser(r), "unit.created", "unit", unit.ID, "Created unit %s", unit.Name); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Unit created.")

	return web.RedirectRoute("units.index")
}

func Edit(r *web.Request) *web.Response {
	unit, err := model.FromRoute[models.Unit](r, "unit")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Units/Form", inertia.Props{"unit": unit})
}

func Update(r *web.Request) *web.Response {
	unit, err := model.FromRoute[models.Unit](r, "unit")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UnitForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &unit, db.Values{"name": form.Name, "abbreviation": form.Abbreviation}); err != nil {
		return web.Fail(err)
	}

	if err := actions.Log(r, models.CurrentUser(r), "unit.updated", "unit", unit.ID, "Updated unit %s", unit.Name); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Unit updated.")

	return web.RedirectRoute("units.index")
}

func Destroy(r *web.Request) *web.Response {
	unit, err := model.FromRoute[models.Unit](r, "unit")
	if err != nil {
		return web.Fail(err)
	}

	used, err := model.Query[models.Product]().WhereEq("unit_id", unit.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if used {
		inertia.Flash(r, "error", "This unit is used by products. Change those products first.")

		return web.Back()
	}

	if err := model.Delete(r, &unit); err != nil {
		return web.Fail(err)
	}

	if err := actions.Log(r, models.CurrentUser(r), "unit.deleted", "unit", unit.ID, "Deleted unit %s", unit.Name); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Unit deleted.")

	return web.RedirectRoute("units.index")
}
