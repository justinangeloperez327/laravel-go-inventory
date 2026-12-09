package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createStockLevelsTable(ctx context.Context) error {
	return schema.Create(ctx, "stock_levels", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("product_id").Constrained().CascadeOnDelete()
		table.ForeignID("warehouse_id").Constrained().CascadeOnDelete()
		table.BigInteger("quantity").Default(0)
		table.Timestamps()

		table.Unique("product_id", "warehouse_id")
	})
}

func createPurchaseOrdersTable(ctx context.Context) error {
	err := schema.Create(ctx, "purchase_orders", func(table *schema.Blueprint) {
		table.ID()
		table.String("number").Length(32).Nullable().Unique()
		table.ForeignID("supplier_id").Constrained().RestrictOnDelete()
		table.ForeignID("warehouse_id").Constrained().RestrictOnDelete()
		table.ForeignID("user_id").Nullable().References("users").NullOnDelete()
		table.String("status").Length(20).Default("draft")
		table.Date("expected_on").Nullable()
		table.Timestamp("ordered_at").Nullable()
		table.Timestamp("received_at").Nullable()
		table.Text("notes").Nullable()
		table.Timestamps()

		table.Index("status")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "purchase_order_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("purchase_order_id").Constrained().CascadeOnDelete()
		table.ForeignID("product_id").Constrained().RestrictOnDelete()
		table.BigInteger("quantity")
		table.Decimal("unit_cost", 12, 2).Default(0)
		table.Timestamps()
	})
}

func createStockMovementsTable(ctx context.Context) error {
	return schema.Create(ctx, "stock_movements", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("product_id").Constrained().RestrictOnDelete()
		table.ForeignID("warehouse_id").Constrained().RestrictOnDelete()
		table.ForeignID("user_id").Nullable().References("users").NullOnDelete()
		table.ForeignID("purchase_order_id").Nullable().References("purchase_orders").NullOnDelete()
		table.String("type").Length(20)
		table.BigInteger("quantity")
		table.BigInteger("balance_after")
		table.String("reference").Length(64).Nullable()
		table.Text("note").Nullable()
		table.Timestamps()

		table.Index("product_id", "created_at")
		table.Index("warehouse_id", "created_at")
		table.Index("reference")
	})
}

func createActivitiesTable(ctx context.Context) error {
	return schema.Create(ctx, "activities", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Nullable().References("users").NullOnDelete()
		table.String("action").Length(50)
		table.String("subject_type").Length(50).Nullable()
		table.BigInteger("subject_id").Nullable()
		table.Text("description")
		table.Timestamps()

		table.Index("created_at")
		table.Index("subject_type", "subject_id")
	})
}
