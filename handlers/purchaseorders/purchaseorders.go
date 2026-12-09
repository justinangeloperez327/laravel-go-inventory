package purchaseorders

import (
	"context"
	"errors"

	"go.laravel.com/date"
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
	Status     string `json:"status"`
	SupplierID *int64 `json:"supplier_id"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Status, rule.In(
		"",
		models.PurchaseOrderDraft,
		models.PurchaseOrderOrdered,
		models.PurchaseOrderReceived,
		models.PurchaseOrderCancelled,
	)))
}

type OrderForm struct {
	SupplierID  int64       `json:"supplier_id"`
	WarehouseID int64       `json:"warehouse_id"`
	ExpectedOn  *date.Date  `json:"expected_on"`
	Notes       *string     `json:"notes"`
	Items       []OrderLine `json:"items"`
}

func (f *OrderForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SupplierID, rule.Required, model.Exists[models.Supplier]()),
		rule.Field(&f.WarehouseID, rule.Required, model.Exists[models.Warehouse]()),
		rule.Field(&f.Notes, rule.Max(2000)),
		rule.Field(&f.Items, rule.Required, rule.Max(100)),
	)
}

func (f *OrderForm) lines() []actions.PurchaseOrderLine {
	lines := make([]actions.PurchaseOrderLine, 0, len(f.Items))
	for _, item := range f.Items {
		lines = append(lines, actions.PurchaseOrderLine{ProductID: item.ProductID, Quantity: item.Quantity, UnitCost: item.UnitCost})
	}

	return lines
}

type OrderLine struct {
	ProductID int64           `json:"product_id"`
	Quantity  int64           `json:"quantity"`
	UnitCost  numeric.Decimal `json:"unit_cost"`
}

func (l *OrderLine) Rules() validation.Rules {
	return validation.For(l,
		rule.Field(&l.ProductID, rule.Required, model.Exists[models.Product]()),
		rule.Field(&l.Quantity, rule.Required, rule.Min(1)),
		rule.Field(&l.UnitCost, rule.Required, rule.Min(0), rule.DecimalBetween(0, 2)),
	)
}

// Summary is a purchase order row in the list, with its total worked out on the server.
type Summary struct {
	models.PurchaseOrder
	Total numeric.Decimal `json:"total"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	orders, err := model.Query[models.PurchaseOrder]().
		With("supplier", "warehouse", "items").
		When(filters.Status != "", func(q *model.Builder[models.PurchaseOrder]) *model.Builder[models.PurchaseOrder] {
			return q.WhereEq("status", filters.Status)
		}).
		When(filters.SupplierID != nil, func(q *model.Builder[models.PurchaseOrder]) *model.Builder[models.PurchaseOrder] {
			return q.WhereEq("supplier_id", *filters.SupplierID)
		}).
		OrderByDesc("id").
		Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	summaries := orders.Map(func(order models.PurchaseOrder) Summary {
		total := order.Total()
		count := len(order.Items)
		order.Items = nil
		order.ItemsCount = &count

		return Summary{PurchaseOrder: order, Total: total}
	})

	suppliers, err := model.Query[models.Supplier]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("PurchaseOrders/Index", inertia.Props{
		"orders":    summaries,
		"suppliers": suppliers,
		"filters":   filters,
	})
}

func Show(r *web.Request) *web.Response {
	order, err := model.Query[models.PurchaseOrder]().
		With("supplier", "warehouse", "user", "items.product.unit").
		FromRoute(r, "purchase_order")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("PurchaseOrders/Show", inertia.Props{"order": order, "total": order.Total()})
}

func Create(r *web.Request) *web.Response {
	options, err := formOptions(r)
	if err != nil {
		return web.Fail(err)
	}
	options["order"] = nil

	return inertia.Render("PurchaseOrders/Form", options)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[OrderForm]()
	if err != nil {
		return web.Fail(err)
	}

	order := models.PurchaseOrder{
		SupplierID:  form.SupplierID,
		WarehouseID: form.WarehouseID,
		ExpectedOn:  form.ExpectedOn,
		Notes:       form.Notes,
	}
	if err := actions.CreatePurchaseOrder(r, models.CurrentUser(r), &order, form.lines()); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Purchase order created as a draft.")

	return web.RedirectRoute("purchase-orders.show", "purchase_order", &order)
}

func Edit(r *web.Request) *web.Response {
	order, err := model.Query[models.PurchaseOrder]().With("items").FromRoute(r, "purchase_order")
	if err != nil {
		return web.Fail(err)
	}
	if !order.IsDraft() {
		inertia.Flash(r, "error", "Only draft purchase orders can be edited.")

		return web.RedirectRoute("purchase-orders.show", "purchase_order", &order)
	}

	options, err := formOptions(r)
	if err != nil {
		return web.Fail(err)
	}
	options["order"] = order

	return inertia.Render("PurchaseOrders/Form", options)
}

func Update(r *web.Request) *web.Response {
	order, err := model.FromRoute[models.PurchaseOrder](r, "purchase_order")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[OrderForm]()
	if err != nil {
		return web.Fail(err)
	}

	err = actions.UpdatePurchaseOrder(r, models.CurrentUser(r), &order, db.Values{
		"supplier_id":  form.SupplierID,
		"warehouse_id": form.WarehouseID,
		"expected_on":  form.ExpectedOn,
		"notes":        form.Notes,
	}, form.lines())
	if errors.Is(err, actions.ErrPurchaseOrderLocked) {
		inertia.Flash(r, "error", "Only draft purchase orders can be edited.")

		return web.RedirectRoute("purchase-orders.show", "purchase_order", &order)
	}
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Purchase order updated.")

	return web.RedirectRoute("purchase-orders.show", "purchase_order", &order)
}

func Destroy(r *web.Request) *web.Response {
	order, err := model.FromRoute[models.PurchaseOrder](r, "purchase_order")
	if err != nil {
		return web.Fail(err)
	}
	if !order.IsDraft() {
		inertia.Flash(r, "error", "Only draft purchase orders can be deleted. Cancel it instead.")

		return web.Back()
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Delete(ctx, &order); err != nil {
			return err
		}

		return actions.Log(ctx, models.CurrentUser(r), "purchase_order.deleted", "purchase_order", order.ID, "Deleted draft purchase order #%d", order.ID)
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Draft purchase order deleted.")

	return web.RedirectRoute("purchase-orders.index")
}

func formOptions(ctx context.Context) (inertia.Props, error) {
	suppliers, err := model.Query[models.Supplier]().OrderBy("name").Get(ctx)
	if err != nil {
		return nil, err
	}

	warehouses, err := model.Query[models.Warehouse]().OrderBy("name").Get(ctx)
	if err != nil {
		return nil, err
	}

	products, err := model.Query[models.Product]().Scope(models.Active).With("unit").OrderBy("name").Get(ctx)
	if err != nil {
		return nil, err
	}

	return inertia.Props{"suppliers": suppliers, "warehouses": warehouses, "products": products}, nil
}
