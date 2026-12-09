package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions"
	"app/models"
)

// stock records an opening receipt so a test starts with quantity on hand.
func stock(t *testing.T, client *laraveltest.Client, product models.Product, warehouse models.Warehouse, quantity int64) {
	t.Helper()

	_, err := actions.RecordMovement(client.Context(), nil, actions.Movement{
		ProductID:   product.ID,
		WarehouseID: warehouse.ID,
		Type:        models.MovementReceipt,
		Quantity:    quantity,
	})
	if err != nil {
		t.Fatal(err)
	}
}

func onHand(t *testing.T, client *laraveltest.Client, product models.Product, warehouse models.Warehouse) int64 {
	t.Helper()

	level, err := model.Query[models.StockLevel]().
		WhereEq("product_id", product.ID).
		WhereEq("warehouse_id", warehouse.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return level.Quantity
}

func path(format string, args ...any) string {
	return fmt.Sprintf(format, args...)
}

func itoa(id int64) string {
	return fmt.Sprint(id)
}

func mustDecimal(t *testing.T, s string) numeric.Decimal {
	t.Helper()

	d, err := numeric.Parse(s)
	if err != nil {
		t.Fatal(err)
	}

	return d
}
