package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCategoriesTable(ctx context.Context) error {
	return schema.Create(ctx, "categories", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.Text("description").Nullable()
		table.Timestamps()
	})
}

func createUnitsTable(ctx context.Context) error {
	return schema.Create(ctx, "units", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.String("abbreviation").Length(20).Unique()
		table.Timestamps()
	})
}

func createSuppliersTable(ctx context.Context) error {
	return schema.Create(ctx, "suppliers", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.String("contact_name").Nullable()
		table.String("email").Nullable()
		table.String("phone").Length(50).Nullable()
		table.Text("address").Nullable()
		table.Text("notes").Nullable()
		table.Timestamps()
	})
}

func createWarehousesTable(ctx context.Context) error {
	return schema.Create(ctx, "warehouses", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Length(20).Unique()
		table.String("name")
		table.Text("address").Nullable()
		table.Timestamps()
	})
}

func createProductsTable(ctx context.Context) error {
	return schema.Create(ctx, "products", func(table *schema.Blueprint) {
		table.ID()
		table.String("sku").Length(64).Unique()
		table.String("barcode").Length(64).Nullable().Unique()
		table.String("name")
		table.Text("description").Nullable()
		table.ForeignID("category_id").Nullable().References("categories").NullOnDelete()
		table.ForeignID("unit_id").Constrained().RestrictOnDelete()
		table.ForeignID("supplier_id").Nullable().References("suppliers").NullOnDelete()
		table.Decimal("cost_price", 12, 2).Default(0)
		table.Decimal("sale_price", 12, 2).Default(0)
		table.BigInteger("reorder_level").Default(0)
		table.Boolean("is_active").Default(true)
		table.Timestamps()

		table.Index("name")
	})
}
