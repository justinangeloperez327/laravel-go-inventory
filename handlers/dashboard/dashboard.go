package dashboard

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/models"
)

type Stats struct {
	Products           int             `json:"products"`
	Warehouses         int             `json:"warehouses"`
	Suppliers          int             `json:"suppliers"`
	UnitsOnHand        int64           `json:"units_on_hand"`
	StockValue         numeric.Decimal `json:"stock_value"`
	LowStock           int             `json:"low_stock"`
	OpenPurchaseOrders int             `json:"open_purchase_orders"`
}

func Show(r *web.Request) *web.Response {
	stats, err := stats(r)
	if err != nil {
		return web.Fail(err)
	}

	lowStock, err := model.Query[models.Product]().
		Scope(models.Active).
		Scope(models.LowStock).
		With("unit").
		WithSum("stock_levels", "quantity").
		OrderBy("name").
		Limit(8).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	movements, err := model.Query[models.StockMovement]().
		With("product", "warehouse", "user").
		OrderByDesc("id").
		Limit(10).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dashboard", inertia.Props{
		"stats":           stats,
		"lowStock":        lowStock,
		"recentMovements": movements,
	})
}

func stats(ctx context.Context) (Stats, error) {
	var s Stats
	var err error

	if s.Products, err = model.Query[models.Product]().Scope(models.Active).Count(ctx); err != nil {
		return s, err
	}
	if s.Warehouses, err = model.Query[models.Warehouse]().Count(ctx); err != nil {
		return s, err
	}
	if s.Suppliers, err = model.Query[models.Supplier]().Count(ctx); err != nil {
		return s, err
	}
	if s.UnitsOnHand, err = model.Query[models.StockLevel]().Sum[int64](ctx, "quantity"); err != nil {
		return s, err
	}
	if s.LowStock, err = model.Query[models.Product]().Scope(models.Active).Scope(models.LowStock).Count(ctx); err != nil {
		return s, err
	}
	if s.OpenPurchaseOrders, err = model.Query[models.PurchaseOrder]().WhereEq("status", models.PurchaseOrderOrdered).Count(ctx); err != nil {
		return s, err
	}

	s.StockValue, err = db.SelectOne[numeric.Decimal](ctx,
		"select coalesce(sum(stock_levels.quantity * products.cost_price), 0) from stock_levels join products on products.id = stock_levels.product_id",
	)

	return s, err
}
