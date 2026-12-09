package factories

import (
	"strings"

	"go.laravel.com/factory"

	"app/models"
)

var Category = factory.New(func(fake *factory.Faker) models.Category {
	return models.Category{Name: fake.Unique().Word()}
})

var Unit = factory.New(func(fake *factory.Faker) models.Unit {
	code := strings.ToLower(fake.Unique().Alphanumeric(6))

	return models.Unit{Name: "Unit " + code, Abbreviation: code}
})

var Supplier = factory.New(func(fake *factory.Faker) models.Supplier {
	email := fake.Unique().Email()

	return models.Supplier{
		Name:        fake.Unique().Company(),
		ContactName: new(fake.Name()),
		Email:       &email,
		Phone:       new(fake.PhoneNumber()),
	}
})

var Warehouse = factory.New(func(fake *factory.Faker) models.Warehouse {
	return models.Warehouse{
		Code:    strings.ToUpper(fake.Unique().Alphanumeric(6)),
		Name:    fake.City() + " warehouse",
		Address: new(fake.StreetAddress()),
	}
})

// Product makes an active product with a unit of its own and no stock.
var Product = factory.New(func(fake *factory.Faker) models.Product {
	return models.Product{
		SKU:          strings.ToUpper(fake.Unique().Alphanumeric(10)),
		Name:         fake.Words(2),
		CostPrice:    fake.Decimal(100, 5000, 2),
		SalePrice:    fake.Decimal(5000, 9000, 2),
		ReorderLevel: 10,
		IsActive:     true,
	}
}).For("unit", Unit)

func Inactive(_ *factory.Faker, product *models.Product) {
	product.IsActive = false
}

func ReorderAt(level int64) func(*factory.Faker, *models.Product) {
	return func(_ *factory.Faker, product *models.Product) {
		product.ReorderLevel = level
	}
}

// PurchaseOrder makes a draft order with a supplier and warehouse of its own and no items.
var PurchaseOrder = factory.New(func(fake *factory.Faker) models.PurchaseOrder {
	return models.PurchaseOrder{Status: models.PurchaseOrderDraft}
}).For("supplier", Supplier).For("warehouse", Warehouse)
