package stocktransfers

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/stockmovements"
	"app/models"
)

type TransferForm struct {
	ProductID       int64   `json:"product_id"`
	FromWarehouseID int64   `json:"from_warehouse_id"`
	ToWarehouseID   int64   `json:"to_warehouse_id"`
	Quantity        int64   `json:"quantity"`
	Note            *string `json:"note"`
}

func (f *TransferForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ProductID, rule.Required, model.Exists[models.Product]()),
		rule.Field(&f.FromWarehouseID, rule.Required, model.Exists[models.Warehouse]()),
		rule.Field(&f.ToWarehouseID, rule.Required, rule.Different(&f.FromWarehouseID), model.Exists[models.Warehouse]()),
		rule.Field(&f.Quantity, rule.Required, rule.Min(1)),
		rule.Field(&f.Note, rule.Max(1000)),
	)
}

func (f TransferForm) Authorize(r *web.Request) error {
	return auth.Authorize(r, models.MoveStock())
}

type CreateQuery struct {
	ProductID *int64 `json:"product_id"`
}

func Create(r *web.Request) *web.Response {
	query, err := r.Query[CreateQuery]()
	if err != nil {
		return web.Fail(err)
	}

	options, err := stockmovements.Options(r)
	if err != nil {
		return web.Fail(err)
	}
	options["defaults"] = query

	return inertia.Render("StockTransfers/Create", options)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[TransferForm]()
	if err != nil {
		return web.Fail(err)
	}

	reference, err := actions.Transfer(r, form.ProductID, form.FromWarehouseID, form.ToWarehouseID, form.Quantity, form.Note)
	if errors.Is(err, actions.ErrInsufficientStock) {
		return web.Invalid("quantity", "There isn't enough stock in the source warehouse.")
	}
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Transfer "+reference+" recorded.")

	return web.RedirectRoute("stock-movements.index")
}
