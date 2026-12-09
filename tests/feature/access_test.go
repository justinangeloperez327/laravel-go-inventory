package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestStaffCannotReachManagerPages(t *testing.T) {
	client := tests.New(t)
	staff := client.Create(factories.User)
	product := client.Create(factories.Product)

	for _, page := range []string{
		"/products/create",
		path("/products/%d/edit", product.ID),
		"/products/import",
		"/categories",
		"/units",
		"/suppliers",
		"/warehouses/create",
		"/purchase-orders/create",
		"/activity",
		"/users",
	} {
		client.ActingAs(&staff).Get(page).AssertForbidden()
	}

	client.ActingAs(&staff).Delete(path("/products/%d", product.ID)).AssertForbidden()
	client.AssertModelExists(&product)
}

func TestStaffCanWorkWithStock(t *testing.T) {
	client := tests.New(t)
	staff := client.Create(factories.User)
	product := client.Create(factories.Product)

	for _, page := range []string{
		"/dashboard",
		"/products",
		path("/products/%d", product.ID),
		"/warehouses",
		"/stock-movements",
		"/stock-movements/create",
		"/stock-transfers/create",
		"/purchase-orders",
	} {
		client.ActingAs(&staff).Get(page).AssertOK()
	}
}

func TestOnlyAdminsManageUsers(t *testing.T) {
	client := tests.New(t)
	manager := client.Create(factories.Manager)
	admin := client.Create(factories.Admin)

	client.ActingAs(&manager).Get("/users").AssertForbidden()
	client.ActingAs(&admin).Get("/users").AssertOK().AssertInertia("Users/Index")
}

func TestSharedPropsDescribeThePermissions(t *testing.T) {
	client := tests.New(t)
	staff := client.Create(factories.User)
	manager := client.Create(factories.Manager)

	client.ActingAs(&staff).Get("/dashboard").
		AssertProp("auth.user.id", staff.ID).
		AssertProp("auth.can.manageInventory", false).
		AssertProp("auth.can.manageUsers", false)

	client.ActingAs(&manager).Get("/dashboard").
		AssertProp("auth.can.manageInventory", true).
		AssertProp("auth.can.manageUsers", false)
}
