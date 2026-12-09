package products

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Filters struct {
	Search     string `json:"search"`
	CategoryID *int64 `json:"category_id"`
	Status     string `json:"status"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Status, rule.In("", "active", "inactive", "low")))
}

type ProductForm struct {
	SKU          string          `json:"sku" transform:"uppercase"`
	Barcode      *string         `json:"barcode"`
	Name         string          `json:"name"`
	Description  *string         `json:"description"`
	CategoryID   *int64          `json:"category_id"`
	UnitID       int64           `json:"unit_id"`
	SupplierID   *int64          `json:"supplier_id"`
	CostPrice    numeric.Decimal `json:"cost_price"`
	SalePrice    numeric.Decimal `json:"sale_price"`
	ReorderLevel int64           `json:"reorder_level"`
	IsActive     bool            `json:"is_active"`
}

func (f *ProductForm) Rules(r *web.Request) (validation.Rules, error) {
	sku := model.Unique[models.Product]("sku")
	barcode := model.Unique[models.Product]("barcode")
	if id, err := r.PathInt("product"); err == nil {
		sku = sku.Ignore(id)
		barcode = barcode.Ignore(id)
	}

	return validation.For(f,
		rule.Field(&f.SKU, rule.Required, rule.Max(64), rule.AlphaDash, sku),
		rule.Field(&f.Barcode, rule.Max(64), barcode),
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Description, rule.Max(5000)),
		rule.Field(&f.CategoryID, model.Exists[models.Category]()),
		rule.Field(&f.UnitID, rule.Required, model.Exists[models.Unit]()),
		rule.Field(&f.SupplierID, model.Exists[models.Supplier]()),
		rule.Field(&f.CostPrice, rule.Required, rule.Min(0), rule.DecimalBetween(0, 2)),
		rule.Field(&f.SalePrice, rule.Required, rule.Min(0), rule.DecimalBetween(0, 2)),
		rule.Field(&f.ReorderLevel, rule.Min(0)),
	), nil
}

func (f *ProductForm) values() db.Values {
	return db.Values{
		"sku":           f.SKU,
		"barcode":       f.Barcode,
		"name":          f.Name,
		"description":   f.Description,
		"category_id":   f.CategoryID,
		"unit_id":       f.UnitID,
		"supplier_id":   f.SupplierID,
		"cost_price":    f.CostPrice,
		"sale_price":    f.SalePrice,
		"reorder_level": f.ReorderLevel,
		"is_active":     f.IsActive,
	}
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	products, err := Search(filters).
		With("category", "unit").
		WithSum("stock_levels", "quantity").
		OrderBy("name").
		OrderBy("id").
		Paginate(r, r.Page(25))
	if err != nil {
		return web.Fail(err)
	}

	categories, err := model.Query[models.Category]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Products/Index", inertia.Props{
		"products":   products,
		"categories": categories,
		"filters":    filters,
	})
}

// Search applies the product list's filters, so exports list the same products as the page.
func Search(filters Filters) *model.Builder[models.Product] {
	return model.Query[models.Product]().
		When(filters.Search != "", func(q *model.Builder[models.Product]) *model.Builder[models.Product] {
			return q.WhereGroup(func(q *model.Builder[models.Product]) *model.Builder[models.Product] {
				return q.WhereLike("name", "%"+filters.Search+"%", false).
					OrWhereLike("sku", "%"+filters.Search+"%", false).
					OrWhereLike("barcode", "%"+filters.Search+"%", false)
			})
		}).
		When(filters.CategoryID != nil, func(q *model.Builder[models.Product]) *model.Builder[models.Product] {
			return q.WhereEq("category_id", *filters.CategoryID)
		}).
		When(filters.Status == "active", func(q *model.Builder[models.Product]) *model.Builder[models.Product] {
			return q.Scope(models.Active)
		}).
		When(filters.Status == "inactive", func(q *model.Builder[models.Product]) *model.Builder[models.Product] {
			return q.WhereEq("is_active", false)
		}).
		When(filters.Status == "low", func(q *model.Builder[models.Product]) *model.Builder[models.Product] {
			return q.Scope(models.Active).Scope(models.LowStock)
		})
}

func Show(r *web.Request) *web.Response {
	product, err := model.Query[models.Product]().
		With("category", "unit", "supplier").
		WithSum("stock_levels", "quantity").
		FromRoute(r, "product")
	if err != nil {
		return web.Fail(err)
	}

	levels, err := model.Query[models.StockLevel]().
		With("warehouse").
		WhereEq("product_id", product.ID).
		OrderBy("warehouse_id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	movements, err := model.Query[models.StockMovement]().
		With("warehouse", "user").
		WhereEq("product_id", product.ID).
		OrderByDesc("id").
		Limit(15).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Products/Show", inertia.Props{
		"product":   product,
		"levels":    levels,
		"movements": movements,
	})
}

func Create(r *web.Request) *web.Response {
	options, err := formOptions(r)
	if err != nil {
		return web.Fail(err)
	}
	options["product"] = nil

	return inertia.Render("Products/Form", options)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ProductForm]()
	if err != nil {
		return web.Fail(err)
	}

	product := models.Product{
		SKU:          form.SKU,
		Barcode:      form.Barcode,
		Name:         form.Name,
		Description:  form.Description,
		CategoryID:   form.CategoryID,
		UnitID:       form.UnitID,
		SupplierID:   form.SupplierID,
		CostPrice:    form.CostPrice,
		SalePrice:    form.SalePrice,
		ReorderLevel: form.ReorderLevel,
		IsActive:     form.IsActive,
	}
	if err := model.Create(r, &product); err != nil {
		return web.Fail(err)
	}

	if err := actions.Log(r, models.CurrentUser(r), "product.created", "product", product.ID, "Created product %s (%s)", product.Name, product.SKU); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Product created.")

	return web.RedirectRoute("products.show", "product", &product)
}

func Edit(r *web.Request) *web.Response {
	product, err := model.FromRoute[models.Product](r, "product")
	if err != nil {
		return web.Fail(err)
	}

	options, err := formOptions(r)
	if err != nil {
		return web.Fail(err)
	}
	options["product"] = product

	return inertia.Render("Products/Form", options)
}

func Update(r *web.Request) *web.Response {
	product, err := model.FromRoute[models.Product](r, "product")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ProductForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &product, form.values()); err != nil {
		return web.Fail(err)
	}

	if err := actions.Log(r, models.CurrentUser(r), "product.updated", "product", product.ID, "Updated product %s (%s)", product.Name, product.SKU); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Product updated.")

	return web.RedirectRoute("products.show", "product", &product)
}

func Destroy(r *web.Request) *web.Response {
	product, err := model.FromRoute[models.Product](r, "product")
	if err != nil {
		return web.Fail(err)
	}

	used, err := hasHistory(r, product.ID)
	if err != nil {
		return web.Fail(err)
	}
	if used {
		inertia.Flash(r, "error", "This product has stock history. Mark it inactive instead of deleting it.")

		return web.Back()
	}

	if err := model.Delete(r, &product); err != nil {
		return web.Fail(err)
	}

	if err := actions.Log(r, models.CurrentUser(r), "product.deleted", "product", product.ID, "Deleted product %s (%s)", product.Name, product.SKU); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Product deleted.")

	return web.RedirectRoute("products.index")
}

func formOptions(ctx context.Context) (inertia.Props, error) {
	categories, err := model.Query[models.Category]().OrderBy("name").Get(ctx)
	if err != nil {
		return nil, err
	}

	units, err := model.Query[models.Unit]().OrderBy("name").Get(ctx)
	if err != nil {
		return nil, err
	}

	suppliers, err := model.Query[models.Supplier]().OrderBy("name").Get(ctx)
	if err != nil {
		return nil, err
	}

	return inertia.Props{"categories": categories, "units": units, "suppliers": suppliers}, nil
}

func hasHistory(ctx context.Context, productID int64) (bool, error) {
	moved, err := model.Query[models.StockMovement]().WhereEq("product_id", productID).Exists(ctx)
	if err != nil || moved {
		return moved, err
	}

	return model.Query[models.PurchaseOrderItem]().WhereEq("product_id", productID).Exists(ctx)
}
