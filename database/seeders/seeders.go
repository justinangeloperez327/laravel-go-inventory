package seeders

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions"
	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

// database creates one user per role (password "password") and a small working inventory.
func database(ctx context.Context) error {
	admin, err := factories.Admin.Create(ctx, func(user *models.User) {
		user.Name = "Admin User"
		user.Email = "admin@example.com"
	})
	if err != nil {
		return err
	}
	if _, err := factories.Manager.Create(ctx, func(user *models.User) {
		user.Name = "Manager User"
		user.Email = "manager@example.com"
	}); err != nil {
		return err
	}
	if _, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Staff User"
		user.Email = "staff@example.com"
	}); err != nil {
		return err
	}

	return seedInventory(auth.WithUser(ctx, &admin))
}

func seedInventory(ctx context.Context) error {
	units := []models.Unit{{Name: "Pieces", Abbreviation: "pcs"}, {Name: "Boxes", Abbreviation: "box"}}
	if err := model.CreateMany(ctx, units); err != nil {
		return err
	}
	pieces, boxes := units[0], units[1]

	categories := []models.Category{{Name: "Electronics"}, {Name: "Office supplies"}}
	if err := model.CreateMany(ctx, categories); err != nil {
		return err
	}
	electronics, office := categories[0], categories[1]

	supplier := models.Supplier{Name: "Acme Wholesale", ContactName: new("Jordan Lee"), Email: new("orders@acme.test")}
	if err := model.Create(ctx, &supplier); err != nil {
		return err
	}

	warehouses := []models.Warehouse{{Code: "MAIN", Name: "Main warehouse"}, {Code: "ANNEX", Name: "Annex"}}
	if err := model.CreateMany(ctx, warehouses); err != nil {
		return err
	}
	main, annex := warehouses[0], warehouses[1]

	products := []models.Product{
		{SKU: "KB-100", Name: "Wireless keyboard", CategoryID: &electronics.ID, UnitID: pieces.ID, SupplierID: &supplier.ID, CostPrice: numeric.MustParse("18.50"), SalePrice: numeric.MustParse("34.99"), ReorderLevel: 15, IsActive: true},
		{SKU: "MS-200", Name: "Optical mouse", CategoryID: &electronics.ID, UnitID: pieces.ID, SupplierID: &supplier.ID, CostPrice: numeric.MustParse("6.20"), SalePrice: numeric.MustParse("14.99"), ReorderLevel: 20, IsActive: true},
		{SKU: "PP-A4", Name: "A4 printer paper", CategoryID: &office.ID, UnitID: boxes.ID, SupplierID: &supplier.ID, CostPrice: numeric.MustParse("21.00"), SalePrice: numeric.MustParse("29.50"), ReorderLevel: 10, IsActive: true},
		{SKU: "PN-BLK", Name: "Black ballpoint pens", CategoryID: &office.ID, UnitID: boxes.ID, CostPrice: numeric.MustParse("3.75"), SalePrice: numeric.MustParse("7.00"), ReorderLevel: 25, IsActive: true},
	}
	if err := model.CreateMany(ctx, products); err != nil {
		return err
	}

	stock := []struct {
		product   int
		warehouse *models.Warehouse
		quantity  int64
	}{
		{0, &main, 40}, {1, &main, 12}, {1, &annex, 5}, {2, &main, 30}, {3, &annex, 8},
	}
	for _, s := range stock {
		if _, err := actions.RecordMovement(ctx, actions.Movement{
			ProductID:   products[s.product].ID,
			WarehouseID: s.warehouse.ID,
			Type:        models.MovementReceipt,
			Quantity:    s.quantity,
			Reference:   new("OPENING"),
			Note:        new("Opening balance"),
		}); err != nil {
			return err
		}
	}

	return nil
}
