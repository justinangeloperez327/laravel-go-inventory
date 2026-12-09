package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_09_000001_add_role_to_users_table", Run: addRoleToUsersTable},
	{Name: "2026_12_09_000002_create_categories_table", Run: createCategoriesTable},
	{Name: "2026_12_09_000003_create_units_table", Run: createUnitsTable},
	{Name: "2026_12_09_000004_create_suppliers_table", Run: createSuppliersTable},
	{Name: "2026_12_09_000005_create_warehouses_table", Run: createWarehousesTable},
	{Name: "2026_12_09_000006_create_products_table", Run: createProductsTable},
	{Name: "2026_12_09_000007_create_stock_levels_table", Run: createStockLevelsTable},
	{Name: "2026_12_09_000008_create_purchase_orders_table", Run: createPurchaseOrdersTable},
	{Name: "2026_12_09_000009_create_stock_movements_table", Run: createStockMovementsTable},
	{Name: "2026_12_09_000010_create_activities_table", Run: createActivitiesTable},
}
