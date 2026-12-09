package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestStaffCanReceiveStock(t *testing.T) {
	client := tests.New(t)
	staff := client.Create(factories.User)
	product := client.Create(factories.Product)
	warehouse := client.Create(factories.Warehouse)

	client.ActingAs(&staff).Get("/stock-movements/create?type=receipt&product_id="+itoa(product.ID)).
		AssertInertia("StockMovements/Create").
		AssertProp("defaults.product_id", product.ID)

	client.ActingAs(&staff).Post("/stock-movements", url.Values{
		"type":         {"receipt"},
		"product_id":   {itoa(product.ID)},
		"warehouse_id": {itoa(warehouse.ID)},
		"quantity":     {"25"},
		"reference":    {"INV-42"},
	}).AssertRedirect(path("/products/%d", product.ID))

	if got := onHand(t, client, product, warehouse); got != 25 {
		t.Errorf("on hand = %d, want 25", got)
	}
	client.AssertDatabaseHas("stock_movements", map[string]any{
		"product_id": product.ID, "type": "receipt", "quantity": 25, "balance_after": 25, "reference": "INV-42", "user_id": staff.ID,
	})
}

func TestIssuingMoreThanIsOnHandFails(t *testing.T) {
	client := tests.New(t)
	staff := client.Create(factories.User)
	product := client.Create(factories.Product)
	warehouse := client.Create(factories.Warehouse)
	stock(t, client, product, warehouse, 5)

	issue := func(quantity string) url.Values {
		return url.Values{"type": {"issue"}, "product_id": {itoa(product.ID)}, "warehouse_id": {itoa(warehouse.ID)}, "quantity": {quantity}}
	}

	client.ActingAs(&staff).From("/stock-movements/create").Post("/stock-movements", issue("6")).
		AssertRedirectBackWithErrors("quantity")
	if got := onHand(t, client, product, warehouse); got != 5 {
		t.Errorf("on hand = %d after a rejected issue, want 5", got)
	}

	client.ActingAs(&staff).Post("/stock-movements", issue("5")).AssertValid()
	if got := onHand(t, client, product, warehouse); got != 0 {
		t.Errorf("on hand = %d, want 0", got)
	}
	client.AssertDatabaseHas("stock_movements", map[string]any{"type": "issue", "quantity": -5, "balance_after": 0})
}

func TestOnlyManagersCanAdjustStock(t *testing.T) {
	client := tests.New(t)
	staff := client.Create(factories.User)
	manager := client.Create(factories.Manager)
	product := client.Create(factories.Product)
	warehouse := client.Create(factories.Warehouse)
	stock(t, client, product, warehouse, 10)
	adjustment := url.Values{"type": {"adjustment"}, "product_id": {itoa(product.ID)}, "warehouse_id": {itoa(warehouse.ID)}, "quantity": {"-3"}}

	client.ActingAs(&staff).Post("/stock-movements", adjustment).AssertForbidden()

	client.ActingAs(&manager).Post("/stock-movements", adjustment).AssertValid()
	if got := onHand(t, client, product, warehouse); got != 7 {
		t.Errorf("on hand = %d, want 7", got)
	}
}

func TestAdjustmentsCannotBeZero(t *testing.T) {
	client := tests.New(t)
	manager := client.Create(factories.Manager)
	product := client.Create(factories.Product)
	warehouse := client.Create(factories.Warehouse)

	client.ActingAs(&manager).From("/stock-movements/create").Post("/stock-movements", url.Values{
		"type": {"adjustment"}, "product_id": {itoa(product.ID)}, "warehouse_id": {itoa(warehouse.ID)}, "quantity": {"0"},
	}).AssertInvalid("quantity")
}

func TestStockCanBeTransferredBetweenWarehouses(t *testing.T) {
	client := tests.New(t)
	staff := client.Create(factories.User)
	product := client.Create(factories.Product)
	main := client.Create(factories.Warehouse)
	annex := client.Create(factories.Warehouse)
	stock(t, client, product, main, 10)

	client.ActingAs(&staff).Get("/stock-transfers/create?product_id="+itoa(product.ID)).
		AssertInertia("StockTransfers/Create").
		AssertProp("defaults.product_id", product.ID)

	client.ActingAs(&staff).Post("/stock-transfers", url.Values{
		"product_id":        {itoa(product.ID)},
		"from_warehouse_id": {itoa(main.ID)},
		"to_warehouse_id":   {itoa(annex.ID)},
		"quantity":          {"4"},
	}).AssertRedirect("/stock-movements")

	if from, to := onHand(t, client, product, main), onHand(t, client, product, annex); from != 6 || to != 4 {
		t.Errorf("main = %d, annex = %d, want 6 and 4", from, to)
	}

	movements, err := model.Query[models.StockMovement]().WhereIn("type", []models.MovementType{models.MovementTransferOut, models.MovementTransferIn}).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(movements) != 2 || movements[0].Reference == nil || movements[1].Reference == nil || *movements[0].Reference != *movements[1].Reference {
		t.Errorf("transfer movements should share one reference: %+v", movements)
	}
}

func TestTransfersCannotOverdrawOrStayInPlace(t *testing.T) {
	client := tests.New(t)
	staff := client.Create(factories.User)
	product := client.Create(factories.Product)
	main := client.Create(factories.Warehouse)
	annex := client.Create(factories.Warehouse)
	stock(t, client, product, main, 2)

	client.ActingAs(&staff).From("/stock-transfers/create").Post("/stock-transfers", url.Values{
		"product_id": {itoa(product.ID)}, "from_warehouse_id": {itoa(main.ID)}, "to_warehouse_id": {itoa(annex.ID)}, "quantity": {"3"},
	}).AssertInvalid("quantity")

	client.ActingAs(&staff).From("/stock-transfers/create").Post("/stock-transfers", url.Values{
		"product_id": {itoa(product.ID)}, "from_warehouse_id": {itoa(main.ID)}, "to_warehouse_id": {itoa(main.ID)}, "quantity": {"1"},
	}).AssertInvalid("to_warehouse_id")

	if got := onHand(t, client, product, main); got != 2 {
		t.Errorf("on hand = %d, want 2", got)
	}
	client.AssertDatabaseMissing("stock_movements", map[string]any{"type": "transfer_out"})
}

func TestTheMovementHistoryFilters(t *testing.T) {
	client := tests.New(t)
	staff := client.Create(factories.User)
	product := client.Create(factories.Product)
	other := client.Create(factories.Product)
	warehouse := client.Create(factories.Warehouse)
	stock(t, client, product, warehouse, 3)
	stock(t, client, other, warehouse, 3)

	client.ActingAs(&staff).Get("/stock-movements?product_id="+itoa(product.ID)).
		AssertInertia("StockMovements/Index").
		AssertProp("movements.total", 1).
		AssertProp("movements.data.0.product.id", product.ID)
}

func TestWarehousePagesListTheirStock(t *testing.T) {
	client := tests.New(t)
	staff := client.Create(factories.User)
	product := client.Create(factories.Product)
	warehouse := client.Create(factories.Warehouse)
	stock(t, client, product, warehouse, 8)

	client.ActingAs(&staff).Get(path("/warehouses/%d", warehouse.ID)).
		AssertInertia("Warehouses/Show").
		AssertProp("warehouse.on_hand", 8).
		AssertProp("levels.data.0.product.id", product.ID)
}

func TestWarehousesWithStockCannotBeDeleted(t *testing.T) {
	client := tests.New(t)
	manager := client.Create(factories.Manager)
	warehouse := client.Create(factories.Warehouse)
	stock(t, client, client.Create(factories.Product), warehouse, 1)

	client.ActingAs(&manager).Delete(path("/warehouses/%d", warehouse.ID))
	client.AssertModelExists(&warehouse)
}
