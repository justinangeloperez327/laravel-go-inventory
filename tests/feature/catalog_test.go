package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestManagersCanCreateCategories(t *testing.T) {
	client := tests.New(t)
	manager := client.Create(factories.Manager)

	client.ActingAs(&manager).Get("/categories/create").AssertOK().AssertInertia("Categories/Form")
	client.ActingAs(&manager).Post("/categories", url.Values{"name": {"Tools"}}).AssertRedirect("/categories")

	client.AssertDatabaseHas("categories", map[string]any{"name": "Tools"})
	client.AssertDatabaseHas("activities", map[string]any{"user_id": manager.ID, "action": "category.created"})
}

func TestCategoryNamesAreUnique(t *testing.T) {
	client := tests.New(t)
	manager := client.Create(factories.Manager)
	client.Create(factories.Category, func(c *models.Category) { c.Name = "Tools" })

	client.ActingAs(&manager).From("/categories/create").Post("/categories", url.Values{"name": {"Tools"}}).
		AssertRedirectBackWithErrors("name")
}

func TestUnitsInUseCannotBeDeleted(t *testing.T) {
	client := tests.New(t)
	manager := client.Create(factories.Manager)
	product := client.Create(factories.Product)

	client.ActingAs(&manager).From("/units").Delete(path("/units/%d", product.UnitID)).AssertRedirect("/units")
	client.AssertDatabaseHas("units", map[string]any{"id": product.UnitID})

	unused := client.Create(factories.Unit)
	client.ActingAs(&manager).Delete(path("/units/%d", unused.ID)).AssertRedirect("/units")
	client.AssertModelMissing(&unused)
}

func TestManagersCanCreateProducts(t *testing.T) {
	client := tests.New(t)
	manager := client.Create(factories.Manager)
	unit := client.Create(factories.Unit)
	category := client.Create(factories.Category)

	client.ActingAs(&manager).Get("/products/create").AssertOK().AssertInertia("Products/Form")
	client.ActingAs(&manager).Post("/products", url.Values{
		"sku":           {"wid-001"},
		"name":          {"Widget"},
		"unit_id":       {itoa(unit.ID)},
		"category_id":   {itoa(category.ID)},
		"cost_price":    {"2.50"},
		"sale_price":    {"4.00"},
		"reorder_level": {"5"},
		"is_active":     {"1"},
	}).AssertValid()

	product, err := model.Query[models.Product]().WhereEq("sku", "WID-001").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if product.Name != "Widget" || !product.IsActive || !product.CostPrice.Equal(numeric.MustParse("2.50")) {
		t.Errorf("product = %+v", product)
	}
}

func TestProductsNeedAUniqueSKUAndValidPrices(t *testing.T) {
	client := tests.New(t)
	manager := client.Create(factories.Manager)
	existing := client.Create(factories.Product)

	client.ActingAs(&manager).From("/products/create").Post("/products", url.Values{
		"sku":           {existing.SKU},
		"name":          {"Copy"},
		"unit_id":       {itoa(existing.UnitID)},
		"cost_price":    {"-1"},
		"sale_price":    {"1.999"},
		"reorder_level": {"0"},
	}).AssertInvalid("sku", "cost_price", "sale_price")
}

func TestProductsCanBeUpdated(t *testing.T) {
	client := tests.New(t)
	manager := client.Create(factories.Manager)
	product := client.Create(factories.Product)

	client.ActingAs(&manager).Get(path("/products/%d/edit", product.ID)).AssertOK().AssertProp("product.id", product.ID)
	client.ActingAs(&manager).Put(path("/products/%d", product.ID), url.Values{
		"sku":           {product.SKU},
		"name":          {"Renamed"},
		"unit_id":       {itoa(product.UnitID)},
		"cost_price":    {"1.00"},
		"sale_price":    {"2.00"},
		"reorder_level": {"3"},
	}).AssertRedirect(path("/products/%d", product.ID))

	client.AssertDatabaseHas("products", map[string]any{"id": product.ID, "name": "Renamed", "is_active": false, "reorder_level": 3})
	client.AssertDatabaseHas("activities", map[string]any{
		"user_id": manager.ID, "action": "product.updated", "subject_id": product.ID, "description": "Updated product Renamed (" + product.SKU + ")",
	})
}

func TestProductsWithStockCannotBeDeleted(t *testing.T) {
	client := tests.New(t)
	manager := client.Create(factories.Manager)
	product := client.Create(factories.Product)
	stock(t, client, product, client.Create(factories.Warehouse), 3)

	client.ActingAs(&manager).Delete(path("/products/%d", product.ID))
	client.AssertModelExists(&product)

	empty := client.Create(factories.Product)
	client.ActingAs(&manager).Delete(path("/products/%d", empty.ID)).AssertRedirect("/products")
	client.AssertModelMissing(&empty)
}

func TestTheProductListFilters(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	warehouse := client.Create(factories.Warehouse)
	low := client.Create(factories.Product, func(p *models.Product) { p.Name = "Low widget"; p.ReorderLevel = 10 })
	plenty := client.Create(factories.Product, func(p *models.Product) { p.Name = "Plenty widget"; p.ReorderLevel = 10 })
	client.Create(factories.Product.State(factories.Inactive), func(p *models.Product) { p.Name = "Old gadget" })
	stock(t, client, low, warehouse, 4)
	stock(t, client, plenty, warehouse, 40)

	client.ActingAs(&user).Get("/products?search=widget").
		AssertInertia("Products/Index").
		AssertProp("products.total", 2)

	client.ActingAs(&user).Get("/products?status=low").
		AssertProp("products.total", 1).
		AssertProp("products.data.0.id", low.ID).
		AssertProp("products.data.0.on_hand", 4)

	client.ActingAs(&user).Get("/products?status=inactive").AssertProp("products.total", 1)
}

func TestProductPagesShowStockByWarehouse(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	product := client.Create(factories.Product)
	warehouse := client.Create(factories.Warehouse)
	stock(t, client, product, warehouse, 12)

	client.ActingAs(&user).Get(path("/products/%d", product.ID)).
		AssertInertia("Products/Show").
		AssertProp("product.on_hand", 12).
		AssertProp("levels.0.warehouse.id", warehouse.ID).
		AssertProp("movements.0.type", "receipt")
}

func TestWarehousesCanBeManaged(t *testing.T) {
	client := tests.New(t)
	manager := client.Create(factories.Manager)

	client.ActingAs(&manager).Post("/warehouses", url.Values{"code": {"north"}, "name": {"North"}}).AssertValid()
	client.AssertDatabaseHas("warehouses", map[string]any{"code": "NORTH", "name": "North"})

	client.ActingAs(&manager).Get("/warehouses").AssertInertia("Warehouses/Index").AssertProp("warehouses.total", 1)
}

func TestSuppliersCanBeManaged(t *testing.T) {
	client := tests.New(t)
	manager := client.Create(factories.Manager)

	client.ActingAs(&manager).Post("/suppliers", url.Values{"name": {"Acme"}, "email": {"orders@acme.test"}}).AssertRedirect("/suppliers")
	client.AssertDatabaseHas("suppliers", map[string]any{"name": "Acme", "email": "orders@acme.test"})

	client.ActingAs(&manager).Get("/suppliers?search=acme").AssertInertia("Suppliers/Index").AssertProp("suppliers.total", 1)
}
