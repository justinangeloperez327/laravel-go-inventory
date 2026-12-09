package receivedpurchaseorders

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.MoveStock()); err != nil {
		return web.Fail(err)
	}

	order, err := model.FromRoute[models.PurchaseOrder](r, "purchase_order")
	if err != nil {
		return web.Fail(err)
	}

	err = actions.ReceivePurchaseOrder(r, models.CurrentUser(r), &order)
	if errors.Is(err, actions.ErrPurchaseOrderLocked) {
		inertia.Flash(r, "error", "This purchase order is "+string(order.Status)+", so that action is no longer possible.")

		return web.Back()
	}
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Purchase order received. Stock has been added to the warehouse.")

	return web.RedirectRoute("purchase-orders.show", "purchase_order", &order)
}
