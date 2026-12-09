package warehouses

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

type WarehouseForm struct {
	Code    string  `json:"code" transform:"uppercase"`
	Name    string  `json:"name"`
	Address *string `json:"address"`
}

func (f *WarehouseForm) Rules(r *web.Request) (validation.Rules, error) {
	unique := model.Unique[models.Warehouse]("code")
	if id, err := r.PathInt("warehouse"); err == nil {
		unique = unique.Ignore(id)
	}

	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Max(20), rule.AlphaDash, unique),
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Address, rule.Max(1000)),
	), nil
}

type StockFilters struct {
	Search string `json:"search"`
}

func Index(r *web.Request) *web.Response {
	warehouses, err := model.Query[models.Warehouse]().
		WithSum("stock_levels", "quantity").
		OrderBy("name").
		OrderBy("id").
		Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Warehouses/Index", inertia.Props{"warehouses": warehouses})
}

func Show(r *web.Request) *web.Response {
	warehouse, err := model.Query[models.Warehouse]().WithSum("stock_levels", "quantity").FromRoute(r, "warehouse")
	if err != nil {
		return web.Fail(err)
	}

	filters, err := r.Query[StockFilters]()
	if err != nil {
		return web.Fail(err)
	}

	levels, err := model.Query[models.StockLevel]().
		With("product.unit").
		Join("products", "products.id", "=", "product_id").
		WhereEq("warehouse_id", warehouse.ID).
		When(filters.Search != "", func(q *model.Builder[models.StockLevel]) *model.Builder[models.StockLevel] {
			return q.WhereGroup(func(q *model.Builder[models.StockLevel]) *model.Builder[models.StockLevel] {
				return q.WhereLike("products.name", "%"+filters.Search+"%", false).
					OrWhereLike("products.sku", "%"+filters.Search+"%", false)
			})
		}).
		OrderBy("products.name").
		OrderBy("stock_levels.id").
		Paginate(r, r.Page(25))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Warehouses/Show", inertia.Props{
		"warehouse": warehouse,
		"levels":    levels,
		"filters":   filters,
	})
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Warehouses/Form", inertia.Props{"warehouse": nil})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[WarehouseForm]()
	if err != nil {
		return web.Fail(err)
	}

	warehouse := models.Warehouse{Code: form.Code, Name: form.Name, Address: form.Address}
	if err := model.Create(r, &warehouse); err != nil {
		return web.Fail(err)
	}

	if err := actions.Log(r, models.CurrentUser(r), "warehouse.created", "warehouse", warehouse.ID, "Created warehouse %s", warehouse.Name); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Warehouse created.")

	return web.RedirectRoute("warehouses.show", "warehouse", &warehouse)
}

func Edit(r *web.Request) *web.Response {
	warehouse, err := model.FromRoute[models.Warehouse](r, "warehouse")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Warehouses/Form", inertia.Props{"warehouse": warehouse})
}

func Update(r *web.Request) *web.Response {
	warehouse, err := model.FromRoute[models.Warehouse](r, "warehouse")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[WarehouseForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &warehouse, db.Values{"code": form.Code, "name": form.Name, "address": form.Address}); err != nil {
		return web.Fail(err)
	}

	if err := actions.Log(r, models.CurrentUser(r), "warehouse.updated", "warehouse", warehouse.ID, "Updated warehouse %s", warehouse.Name); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Warehouse updated.")

	return web.RedirectRoute("warehouses.show", "warehouse", &warehouse)
}

func Destroy(r *web.Request) *web.Response {
	warehouse, err := model.FromRoute[models.Warehouse](r, "warehouse")
	if err != nil {
		return web.Fail(err)
	}

	used, err := model.Query[models.StockMovement]().WhereEq("warehouse_id", warehouse.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if !used {
		used, err = model.Query[models.PurchaseOrder]().WhereEq("warehouse_id", warehouse.ID).Exists(r)
		if err != nil {
			return web.Fail(err)
		}
	}
	if used {
		inertia.Flash(r, "error", "This warehouse has stock history, so it can't be deleted.")

		return web.Back()
	}

	if err := model.Delete(r, &warehouse); err != nil {
		return web.Fail(err)
	}

	if err := actions.Log(r, models.CurrentUser(r), "warehouse.deleted", "warehouse", warehouse.ID, "Deleted warehouse %s", warehouse.Name); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Warehouse deleted.")

	return web.RedirectRoute("warehouses.index")
}
