package notifications

import (
	"fmt"

	"go.laravel.com/mail"
	"go.laravel.com/notification"

	"app/models"
)

type LowStockItem struct {
	SKU          string
	Name         string
	Unit         string
	OnHand       int64
	ReorderLevel int64
}

type LowStock struct {
	Items []LowStockItem
}

func (n LowStock) Messages(user *models.User) (notification.Messages, error) {
	subject := fmt.Sprintf("%d products are low on stock", len(n.Items))
	if len(n.Items) == 1 {
		subject = "1 product is low on stock"
	}

	return notification.Messages{
		Mail: mail.Message{
			Subject: subject,
			View:    "mails.low-stock",
			Data:    map[string]any{"Name": user.Name, "Items": n.Items},
		},
	}, nil
}
