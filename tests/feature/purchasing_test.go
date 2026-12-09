package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func orderForm(supplier models.Supplier, warehouse models.Warehouse, lines ...[3]string) url.Values {
	form := url.Values{
		"supplier_id":  {itoa(supplier.ID)},
		"warehouse_id": {itoa(warehouse.ID)},
		"expected_on":  {"2026-12-20"},
	}
	for i, line := range lines {
		prefix := path("items[%d]", i)
		form.Set(prefix+"[product_id]", line[0])
		form.Set(prefix+"[quantity]", line[1])
		form.Set(prefix+"[unit_cost]", line[2])
	}

	return form
}

func TestAPurchaseOrderMovesFromDraftToReceived(t *testing.T) {
	client := tests.New(t)
	manager := client.Create(factories.Manager)
	staff := client.Create(factories.User)
	supplier := client.Create(factories.Supplier)
	warehouse := client.Create(factories.Warehouse)
	bolts := client.Create(factories.Product)
	nuts := client.Create(factories.Product)

	client.ActingAs(&manager).Get("/purchase-orders/create").AssertOK().AssertInertia("PurchaseOrders/Form")
	client.ActingAs(&manager).Post("/purchase-orders", orderForm(supplier, warehouse,
		[3]string{itoa(bolts.ID), "10", "1.25"},
		[3]string{itoa(nuts.ID), "4", "0.50"},
	)).AssertValid()

	order, err := model.Query[models.PurchaseOrder]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("purchase_order_items", 2)

	client.ActingAs(&staff).Get(path("/purchase-orders/%d", order.ID)).
		AssertInertia("PurchaseOrders/Show").
		AssertProp("order.status", "draft").
		AssertProp("total", "14.50")

	client.ActingAs(&staff).Post(path("/purchase-orders/%d/order", order.ID), nil).AssertForbidden()
	client.ActingAs(&manager).Post(path("/purchase-orders/%d/order", order.ID), nil).AssertRedirect(path("/purchase-orders/%d", order.ID))
	client.AssertDatabaseHas("purchase_orders", map[string]any{"id": order.ID, "status": "ordered", "number": "PO-00001"})

	client.ActingAs(&staff).Post(path("/purchase-orders/%d/receive", order.ID), nil).AssertRedirect(path("/purchase-orders/%d", order.ID))
	client.AssertDatabaseHas("purchase_orders", map[string]any{"id": order.ID, "status": "received"})

	if got := onHand(t, client, bolts, warehouse); got != 10 {
		t.Errorf("bolts on hand = %d, want 10", got)
	}
	if got := onHand(t, client, nuts, warehouse); got != 4 {
		t.Errorf("nuts on hand = %d, want 4", got)
	}
	client.AssertDatabaseHas("stock_movements", map[string]any{"purchase_order_id": order.ID, "product_id": bolts.ID, "type": "receipt", "quantity": 10})
	client.AssertDatabaseHas("products", map[string]any{"id": bolts.ID, "cost_price": "1.25"})
}

func TestReceivedOrdersCannotBeReceivedAgain(t *testing.T) {
	client := tests.New(t)
	staff := client.Create(factories.User)
	product := client.Create(factories.Product)
	order := client.Create(factories.PurchaseOrder, func(o *models.PurchaseOrder) { o.Status = models.PurchaseOrderReceived })
	if err := model.Create(client.Context(), &models.PurchaseOrderItem{PurchaseOrderID: order.ID, ProductID: product.ID, Quantity: 3}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&staff).From(path("/purchase-orders/%d", order.ID)).Post(path("/purchase-orders/%d/receive", order.ID), nil).
		AssertRedirectBack()
	client.AssertDatabaseEmpty("stock_movements")
}

func TestOnlyDraftsCanBeEditedOrDeleted(t *testing.T) {
	client := tests.New(t)
	manager := client.Create(factories.Manager)
	product := client.Create(factories.Product)
	ordered := client.Create(factories.PurchaseOrder, func(o *models.PurchaseOrder) { o.Status = models.PurchaseOrderOrdered })
	draft := client.Create(factories.PurchaseOrder)

	client.ActingAs(&manager).Get(path("/purchase-orders/%d/edit", ordered.ID)).AssertRedirect(path("/purchase-orders/%d", ordered.ID))
	client.ActingAs(&manager).Delete(path("/purchase-orders/%d", ordered.ID))
	client.AssertModelExists(&ordered)

	client.ActingAs(&manager).Get(path("/purchase-orders/%d/edit", draft.ID)).AssertOK().AssertProp("order.id", draft.ID)
	client.ActingAs(&manager).Put(path("/purchase-orders/%d", draft.ID), orderForm(*draft.Supplier, *draft.Warehouse,
		[3]string{itoa(product.ID), "7", "2.00"},
	)).AssertRedirect(path("/purchase-orders/%d", draft.ID))
	client.AssertDatabaseHas("purchase_order_items", map[string]any{"purchase_order_id": draft.ID, "product_id": product.ID, "quantity": 7})

	client.ActingAs(&manager).Delete(path("/purchase-orders/%d", draft.ID)).AssertRedirect("/purchase-orders")
	client.AssertModelMissing(&draft)
}

func TestPurchaseOrdersNeedLines(t *testing.T) {
	client := tests.New(t)
	manager := client.Create(factories.Manager)
	supplier := client.Create(factories.Supplier)
	warehouse := client.Create(factories.Warehouse)

	client.ActingAs(&manager).From("/purchase-orders/create").Post("/purchase-orders", orderForm(supplier, warehouse)).
		AssertInvalid("items")

	client.ActingAs(&manager).From("/purchase-orders/create").Post("/purchase-orders", orderForm(supplier, warehouse,
		[3]string{"999", "0", "1.00"},
	)).AssertInvalid("items.0.product_id", "items.0.quantity")
}

func TestOrderedPurchaseOrdersCanBeCancelled(t *testing.T) {
	client := tests.New(t)
	manager := client.Create(factories.Manager)
	order := client.Create(factories.PurchaseOrder, func(o *models.PurchaseOrder) { o.Status = models.PurchaseOrderOrdered })

	client.ActingAs(&manager).Post(path("/purchase-orders/%d/cancel", order.ID), nil).AssertRedirect(path("/purchase-orders/%d", order.ID))
	client.AssertDatabaseHas("purchase_orders", map[string]any{"id": order.ID, "status": "cancelled"})
}

func TestThePurchaseOrderListFiltersByStatus(t *testing.T) {
	client := tests.New(t)
	staff := client.Create(factories.User)
	client.Create(factories.PurchaseOrder)
	ordered := client.Create(factories.PurchaseOrder, func(o *models.PurchaseOrder) { o.Status = models.PurchaseOrderOrdered })

	client.ActingAs(&staff).Get("/purchase-orders?status=ordered").
		AssertInertia("PurchaseOrders/Index").
		AssertProp("orders.total", 1).
		AssertProp("orders.data.0.id", ordered.ID)
}
