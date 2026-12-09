package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/notificationtest"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/notifications"
	"app/tests"
)

const productCSV = "\ufeffsku,name,unit,category,cost_price,sale_price,reorder_level,active\n" +
	"bolt-1,Hex bolt,pcs,Fasteners,0.10,0.25,100,yes\n" +
	"nut-1,Hex nut,pcs,Fasteners,0.05,0.15,,\n" +
	",Missing SKU,pcs,,,,,\n"

func TestProductsCanBeImportedFromCSV(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.Manager)
	existing := client.Create(factories.Product, func(p *models.Product) { p.SKU = "NUT-1"; p.Name = "Old name" })

	result, err := actions.ImportProducts(auth.WithUser(client.Context(), &user), strings.NewReader(productCSV))
	if err != nil {
		t.Fatal(err)
	}

	if result.Created != 1 || result.Updated != 1 || result.Skipped != 1 {
		t.Errorf("result = %+v, want 1 created, 1 updated, 1 skipped", result)
	}
	client.AssertDatabaseHas("products", map[string]any{"sku": "BOLT-1", "name": "Hex bolt", "reorder_level": 100, "is_active": true})
	client.AssertDatabaseHas("products", map[string]any{"id": existing.ID, "name": "Hex nut", "reorder_level": existing.ReorderLevel})
	client.AssertDatabaseCount("categories", 1)
	client.AssertDatabaseHas("activities", map[string]any{"action": "product.imported", "user_id": user.ID})
	client.AssertDatabaseMissing("activities", map[string]any{"description": "Created product Hex bolt (BOLT-1)"})
}

func TestUploadingACSVQueuesAnImport(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	manager := client.Create(factories.Manager)

	client.ActingAs(&manager).Get("/products/import").AssertOK().AssertInertia("Products/Import")
	client.ActingAs(&manager).Upload("/products/import", nil, webtest.File{
		Field:   "file",
		Name:    "products.csv",
		Content: []byte(productCSV),
	}).AssertRedirect("/products")

	client.AssertDatabaseHas("products", map[string]any{"sku": "BOLT-1"})
	client.AssertDatabaseHas("products", map[string]any{"sku": "NUT-1"})
}

func TestImportsRejectOtherFileTypes(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	manager := client.Create(factories.Manager)

	client.ActingAs(&manager).From("/products/import").
		Upload("/products/import", nil, webtest.FakeFile("file", "products.pdf", 2)).
		AssertInvalid("file")
}

func TestProductsCanBeExported(t *testing.T) {
	client := tests.New(t)
	staff := client.Create(factories.User)
	product := client.Create(factories.Product, func(p *models.Product) { p.SKU = "EXP-1" })
	stock(t, client, product, client.Create(factories.Warehouse), 9)

	res := client.ActingAs(&staff).Get("/products/export").
		AssertOK().
		AssertDownload("products-" + client.Now().Format("2006-01-02") + ".csv")

	if !strings.Contains(res.Body, "sku,barcode,name") || !strings.Contains(res.Body, "EXP-1") || !strings.Contains(res.Body, ",9,true") {
		t.Errorf("export body:\n%s", res.Body)
	}
}

func TestStockLevelsCanBeExported(t *testing.T) {
	client := tests.New(t)
	staff := client.Create(factories.User)
	product := client.Create(factories.Product, func(p *models.Product) { p.SKU = "EXP-2" })
	warehouse := client.Create(factories.Warehouse)
	stock(t, client, product, warehouse, 6)

	res := client.ActingAs(&staff).Get("/stock/export").AssertOK()

	if !strings.Contains(res.Body, "EXP-2") || !strings.Contains(res.Body, warehouse.Code) {
		t.Errorf("export body:\n%s", res.Body)
	}
}

func TestLowStockAlertsGoToManagers(t *testing.T) {
	client := tests.New(t)
	sent := notificationtest.New(client)
	admin := client.Create(factories.Admin)
	manager := client.Create(factories.Manager)
	staff := client.Create(factories.User)
	warehouse := client.Create(factories.Warehouse)
	low := client.Create(factories.Product.State(factories.ReorderAt(10)), func(p *models.Product) { p.SKU = "LOW-1" })
	stock(t, client, low, warehouse, 3)
	healthy := client.Create(factories.Product.State(factories.ReorderAt(10)))
	stock(t, client, healthy, warehouse, 30)
	client.Create(factories.Product.State(factories.ReorderAt(0)))
	client.Create(factories.Product.State(factories.ReorderAt(10), factories.Inactive))

	if result := client.Attempt(jobs.CheckLowStock{}); result.Err != nil {
		t.Fatal(result.Err)
	}

	for _, user := range []*models.User{&admin, &manager} {
		sent.AssertSentTo(user, func(alert notificationtest.Sent[notifications.LowStock]) bool {
			return len(alert.Notification.Items) == 1 && alert.Notification.Items[0].SKU == "LOW-1" && alert.Mail != nil
		})
	}
	sent.AssertNotSentTo[notifications.LowStock](&staff)
}

func TestNoAlertIsSentWhenStockIsHealthy(t *testing.T) {
	client := tests.New(t)
	sent := notificationtest.New(client)
	client.Create(factories.Admin)
	product := client.Create(factories.Product.State(factories.ReorderAt(5)))
	stock(t, client, product, client.Create(factories.Warehouse), 50)

	count, err := actions.AlertLowStock(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Errorf("low stock count = %d, want 0", count)
	}
	sent.AssertNothingSent()
}

func TestTheDashboardSummarisesStock(t *testing.T) {
	client := tests.New(t)
	staff := client.Create(factories.User)
	warehouse := client.Create(factories.Warehouse)
	low := client.Create(factories.Product.State(factories.ReorderAt(10)), func(p *models.Product) { p.CostPrice = mustDecimal(t, "2.00") })
	stock(t, client, low, warehouse, 4)
	client.Create(factories.PurchaseOrder, func(o *models.PurchaseOrder) { o.Status = models.PurchaseOrderOrdered })

	client.ActingAs(&staff).Get("/dashboard").
		AssertInertia("Dashboard").
		AssertProp("stats.products", 1).
		AssertProp("stats.units_on_hand", 4).
		AssertProp("stats.low_stock", 1).
		AssertProp("stats.open_purchase_orders", 1).
		AssertProp("lowStock.0.id", low.ID).
		AssertProp("recentMovements.0.product.id", low.ID)
}

func TestManagersCanReadTheActivityLog(t *testing.T) {
	client := tests.New(t)
	manager := client.Create(factories.Manager)
	if err := actions.Log(auth.WithUser(client.Context(), &manager), "test.logged", "", 0, "Did %s", "something"); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&manager).Get("/activity").
		AssertInertia("Activities/Index").
		AssertProp("activities.data.0.description", "Did something")

	if _, err := model.Query[models.Activity]().WhereEq("action", "test.logged").First(client.Context()); err != nil {
		t.Fatal(err)
	}
}
