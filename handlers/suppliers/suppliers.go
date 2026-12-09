package suppliers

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

type SupplierForm struct {
	Name        string  `json:"name"`
	ContactName *string `json:"contact_name"`
	Email       *string `json:"email" transform:"lowercase"`
	Phone       *string `json:"phone"`
	Address     *string `json:"address"`
	Notes       *string `json:"notes"`
}

func (f *SupplierForm) Rules(r *web.Request) (validation.Rules, error) {
	unique := model.Unique[models.Supplier]("name")
	if id, err := r.PathInt("supplier"); err == nil {
		unique = unique.Ignore(id)
	}

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255), unique),
		rule.Field(&f.ContactName, rule.Max(255)),
		rule.Field(&f.Email, rule.Email, rule.Max(255)),
		rule.Field(&f.Phone, rule.Max(50)),
		rule.Field(&f.Address, rule.Max(1000)),
		rule.Field(&f.Notes, rule.Max(2000)),
	), nil
}

func (f *SupplierForm) values() db.Values {
	return db.Values{
		"name":         f.Name,
		"contact_name": f.ContactName,
		"email":        f.Email,
		"phone":        f.Phone,
		"address":      f.Address,
		"notes":        f.Notes,
	}
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	suppliers, err := model.Query[models.Supplier]().
		When(filters.Search != "", func(q *model.Builder[models.Supplier]) *model.Builder[models.Supplier] {
			return q.WhereGroup(func(q *model.Builder[models.Supplier]) *model.Builder[models.Supplier] {
				return q.WhereLike("name", "%"+filters.Search+"%", false).
					OrWhereLike("contact_name", "%"+filters.Search+"%", false).
					OrWhereLike("email", "%"+filters.Search+"%", false)
			})
		}).
		WithCount("products", "purchase_orders").
		OrderBy("name").
		OrderBy("id").
		Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Suppliers/Index", inertia.Props{"suppliers": suppliers, "filters": filters})
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Suppliers/Form", inertia.Props{"supplier": nil})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SupplierForm]()
	if err != nil {
		return web.Fail(err)
	}

	supplier := models.Supplier{
		Name:        form.Name,
		ContactName: form.ContactName,
		Email:       form.Email,
		Phone:       form.Phone,
		Address:     form.Address,
		Notes:       form.Notes,
	}
	if err := model.Create(r, &supplier); err != nil {
		return web.Fail(err)
	}

	if err := actions.Log(r, models.CurrentUser(r), "supplier.created", "supplier", supplier.ID, "Created supplier %s", supplier.Name); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Supplier created.")

	return web.RedirectRoute("suppliers.index")
}

func Edit(r *web.Request) *web.Response {
	supplier, err := model.FromRoute[models.Supplier](r, "supplier")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Suppliers/Form", inertia.Props{"supplier": supplier})
}

func Update(r *web.Request) *web.Response {
	supplier, err := model.FromRoute[models.Supplier](r, "supplier")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[SupplierForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &supplier, form.values()); err != nil {
		return web.Fail(err)
	}

	if err := actions.Log(r, models.CurrentUser(r), "supplier.updated", "supplier", supplier.ID, "Updated supplier %s", supplier.Name); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Supplier updated.")

	return web.RedirectRoute("suppliers.index")
}

func Destroy(r *web.Request) *web.Response {
	supplier, err := model.FromRoute[models.Supplier](r, "supplier")
	if err != nil {
		return web.Fail(err)
	}

	ordered, err := model.Query[models.PurchaseOrder]().WhereEq("supplier_id", supplier.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if ordered {
		inertia.Flash(r, "error", "This supplier has purchase orders, so it can't be deleted.")

		return web.Back()
	}

	if err := model.Delete(r, &supplier); err != nil {
		return web.Fail(err)
	}

	if err := actions.Log(r, models.CurrentUser(r), "supplier.deleted", "supplier", supplier.ID, "Deleted supplier %s", supplier.Name); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Supplier deleted.")

	return web.RedirectRoute("suppliers.index")
}
