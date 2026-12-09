package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/access"
	"app/handlers/accountpasswords"
	"app/handlers/activities"
	"app/handlers/cancelledpurchaseorders"
	"app/handlers/categories"
	"app/handlers/dashboard"
	"app/handlers/orderedpurchaseorders"
	"app/handlers/passwords"
	"app/handlers/productexports"
	"app/handlers/productimports"
	"app/handlers/products"
	"app/handlers/profile"
	"app/handlers/purchaseorders"
	"app/handlers/receivedpurchaseorders"
	"app/handlers/sessions"
	"app/handlers/stockexports"
	"app/handlers/stockmovements"
	"app/handlers/stocktransfers"
	"app/handlers/suppliers"
	"app/handlers/units"
	"app/handlers/users"
	"app/handlers/warehouses"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", func(*web.Request) *web.Response {
		return web.RedirectRoute("dashboard")
	})

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
		route.Get("/forgot-password", passwords.ShowForgotPassword).Name("password.request")
		route.Post("/forgot-password", passwords.SendResetLink).Name("password.email")
		route.Get("/reset-password/{token}", passwords.ShowResetPassword).Name("password.reset")
		route.Post("/reset-password", passwords.ResetPassword).Name("password.store")
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")
		route.Get("/dashboard", dashboard.Show).Name("dashboard")

		route.Prefix("/settings").Name("settings.").Group(func(route *routing.Router) {
			route.Singleton("profile", routing.Singleton{Edit: profile.Edit, Update: profile.Update})
			route.Singleton("password", routing.Singleton{Edit: accountpasswords.Edit, Update: accountpasswords.Update})
		})

		manager := route.Middleware(access.ManageInventory{})

		manager.Get("/products/import", productimports.Create).Name("products.import.create")
		manager.Post("/products/import", productimports.Store).Name("products.import.store")
		route.Get("/products/export", productexports.Show).Name("products.export")
		route.Get("/stock/export", stockexports.Show).Name("stock.export")

		route.Resource("products", routing.Resource{Index: products.Index, Show: products.Show})
		manager.Resource("products", routing.Resource{
			Create:  products.Create,
			Store:   products.Store,
			Edit:    products.Edit,
			Update:  products.Update,
			Destroy: products.Destroy,
		})

		route.Resource("warehouses", routing.Resource{Index: warehouses.Index, Show: warehouses.Show})
		manager.Resource("warehouses", routing.Resource{
			Create:  warehouses.Create,
			Store:   warehouses.Store,
			Edit:    warehouses.Edit,
			Update:  warehouses.Update,
			Destroy: warehouses.Destroy,
		})

		manager.Resource("categories", routing.Resource{
			Index:   categories.Index,
			Create:  categories.Create,
			Store:   categories.Store,
			Edit:    categories.Edit,
			Update:  categories.Update,
			Destroy: categories.Destroy,
		})
		manager.Resource("units", routing.Resource{
			Index:   units.Index,
			Create:  units.Create,
			Store:   units.Store,
			Edit:    units.Edit,
			Update:  units.Update,
			Destroy: units.Destroy,
		})
		manager.Resource("suppliers", routing.Resource{
			Index:   suppliers.Index,
			Create:  suppliers.Create,
			Store:   suppliers.Store,
			Edit:    suppliers.Edit,
			Update:  suppliers.Update,
			Destroy: suppliers.Destroy,
		})

		route.Resource("stock-movements", routing.Resource{
			Index:     stockmovements.Index,
			Create:    stockmovements.Create,
			Store:     stockmovements.Store,
			Parameter: "stock_movement",
		})
		route.Resource("stock-transfers", routing.Resource{
			Create:    stocktransfers.Create,
			Store:     stocktransfers.Store,
			Parameter: "stock_transfer",
		})

		route.Resource("purchase-orders", routing.Resource{
			Index:     purchaseorders.Index,
			Show:      purchaseorders.Show,
			Parameter: "purchase_order",
		})
		manager.Resource("purchase-orders", routing.Resource{
			Create:    purchaseorders.Create,
			Store:     purchaseorders.Store,
			Edit:      purchaseorders.Edit,
			Update:    purchaseorders.Update,
			Destroy:   purchaseorders.Destroy,
			Parameter: "purchase_order",
		})
		route.Prefix("/purchase-orders/{purchase_order}").Name("purchase-orders.").Group(func(route *routing.Router) {
			route.Post("/order", orderedpurchaseorders.Store).Name("order")
			route.Post("/receive", receivedpurchaseorders.Store).Name("receive")
			route.Post("/cancel", cancelledpurchaseorders.Store).Name("cancel")
		})

		manager.Get("/activity", activities.Index).Name("activities.index")

		route.Middleware(access.ManageUsers{}).Resource("users", routing.Resource{
			Index:   users.Index,
			Create:  users.Create,
			Store:   users.Store,
			Edit:    users.Edit,
			Update:  users.Update,
			Destroy: users.Destroy,
		})
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
