package categories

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

type Filters struct {
	Search string `json:"search"`
}

type CategoryForm struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

func (f *CategoryForm) Rules(r *web.Request) (validation.Rules, error) {
	unique := model.Unique[models.Category]("name")
	if id, err := r.PathInt("category"); err == nil {
		unique = unique.Ignore(id)
	}

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255), unique),
		rule.Field(&f.Description, rule.Max(2000)),
	), nil
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	categories, err := model.Query[models.Category]().
		When(filters.Search != "", func(q *model.Builder[models.Category]) *model.Builder[models.Category] {
			return q.WhereLike("name", "%"+filters.Search+"%", false)
		}).
		WithCount("products").
		OrderBy("name").
		OrderBy("id").
		Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Categories/Index", inertia.Props{"categories": categories, "filters": filters})
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Categories/Form", inertia.Props{"category": nil})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[CategoryForm]()
	if err != nil {
		return web.Fail(err)
	}

	category := models.Category{Name: form.Name, Description: form.Description}
	if err := model.Create(r, &category); err != nil {
		return web.Fail(err)
	}

	if err := actions.Log(r, models.CurrentUser(r), "category.created", "category", category.ID, "Created category %s", category.Name); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Category created.")

	return web.RedirectRoute("categories.index")
}

func Edit(r *web.Request) *web.Response {
	category, err := model.FromRoute[models.Category](r, "category")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Categories/Form", inertia.Props{"category": category})
}

func Update(r *web.Request) *web.Response {
	category, err := model.FromRoute[models.Category](r, "category")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[CategoryForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &category, db.Values{"name": form.Name, "description": form.Description}); err != nil {
		return web.Fail(err)
	}

	if err := actions.Log(r, models.CurrentUser(r), "category.updated", "category", category.ID, "Updated category %s", category.Name); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Category updated.")

	return web.RedirectRoute("categories.index")
}

func Destroy(r *web.Request) *web.Response {
	category, err := model.FromRoute[models.Category](r, "category")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &category); err != nil {
		return web.Fail(err)
	}

	if err := actions.Log(r, models.CurrentUser(r), "category.deleted", "category", category.ID, "Deleted category %s", category.Name); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Category deleted. Its products are now uncategorized.")

	return web.RedirectRoute("categories.index")
}
