package actions

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/notification"

	"app/models"
	"app/notifications"
)

// AlertLowStock emails every administrator and manager a list of active products at or below their reorder level.
func AlertLowStock(ctx context.Context) (int, error) {
	products, err := model.Query[models.Product]().
		Scope(models.Active).
		Scope(models.LowStock).
		With("unit").
		WithSum("stock_levels", "quantity").
		OrderBy("name").
		Get(ctx)
	if err != nil || len(products) == 0 {
		return 0, err
	}

	recipients, err := model.Query[models.User]().WhereIn("role", []models.Role{models.RoleAdmin, models.RoleManager}).Get(ctx)
	if err != nil || len(recipients) == 0 {
		return len(products), err
	}

	alert := notifications.LowStock{Items: make([]notifications.LowStockItem, 0, len(products))}
	for _, product := range products {
		var onHand int64
		if product.OnHand != nil {
			onHand = *product.OnHand
		}

		alert.Items = append(alert.Items, notifications.LowStockItem{
			SKU:          product.SKU,
			Name:         product.Name,
			Unit:         product.Unit.Abbreviation,
			OnHand:       onHand,
			ReorderLevel: product.ReorderLevel,
		})
	}

	return len(products), notification.SendAll(ctx, alert, recipients)
}
