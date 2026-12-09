package actions

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

type PurchaseOrderLine struct {
	ProductID int64
	Quantity  int64
	UnitCost  numeric.Decimal
}

func CreatePurchaseOrder(ctx context.Context, order *models.PurchaseOrder, lines []PurchaseOrderLine) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if user := models.CurrentUser(ctx); user != nil {
			order.UserID = &user.ID
		}
		order.Status = models.PurchaseOrderDraft
		if err := model.Create(ctx, order); err != nil {
			return err
		}

		number := fmt.Sprintf("PO-%05d", order.ID)
		if err := model.Update(ctx, order, db.Values{"number": number}); err != nil {
			return err
		}

		if err := replaceLines(ctx, order, lines); err != nil {
			return err
		}

		return Log(ctx, "purchase_order.created", "purchase_order", order.ID, "Created purchase order %s", number)
	})
}

func UpdatePurchaseOrder(ctx context.Context, order *models.PurchaseOrder, values db.Values, lines []PurchaseOrderLine) error {
	if !order.IsDraft() {
		return models.ErrPurchaseOrderLocked
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, order, values); err != nil {
			return err
		}

		if err := replaceLines(ctx, order, lines); err != nil {
			return err
		}

		return Log(ctx, "purchase_order.updated", "purchase_order", order.ID, "Updated purchase order %s", orderNumber(order))
	})
}

// DeletePurchaseOrder throws away a draft. The model refuses to delete any other order.
func DeletePurchaseOrder(ctx context.Context, order *models.PurchaseOrder) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Delete(ctx, order); err != nil {
			return err
		}

		return Log(ctx, "purchase_order.deleted", "purchase_order", order.ID, "Deleted draft purchase order #%d", order.ID)
	})
}

func MarkOrdered(ctx context.Context, order *models.PurchaseOrder) error {
	if !order.IsDraft() {
		return models.ErrPurchaseOrderLocked
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, order, db.Values{
			"status":     models.PurchaseOrderOrdered,
			"ordered_at": date.Now(ctx),
		}); err != nil {
			return err
		}

		return Log(ctx, "purchase_order.ordered", "purchase_order", order.ID, "Placed purchase order %s", orderNumber(order))
	})
}

func CancelPurchaseOrder(ctx context.Context, order *models.PurchaseOrder) error {
	if order.Status != models.PurchaseOrderDraft && order.Status != models.PurchaseOrderOrdered {
		return models.ErrPurchaseOrderLocked
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, order, db.Values{"status": models.PurchaseOrderCancelled}); err != nil {
			return err
		}

		return Log(ctx, "purchase_order.cancelled", "purchase_order", order.ID, "Cancelled purchase order %s", orderNumber(order))
	})
}

// ReceivePurchaseOrder books every line into the order's warehouse and records the latest cost on each product.
func ReceivePurchaseOrder(ctx context.Context, order *models.PurchaseOrder) error {
	if order.Status != models.PurchaseOrderOrdered {
		return models.ErrPurchaseOrderLocked
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		items, err := model.Query[models.PurchaseOrderItem]().WhereEq("purchase_order_id", order.ID).OrderBy("id").Get(ctx)
		if err != nil {
			return err
		}

		for _, item := range items {
			if _, err := RecordMovement(ctx, Movement{
				ProductID:       item.ProductID,
				WarehouseID:     order.WarehouseID,
				Type:            models.MovementReceipt,
				Quantity:        item.Quantity,
				Reference:       order.Number,
				PurchaseOrderID: &order.ID,
			}); err != nil {
				return err
			}

			if _, err := model.Query[models.Product]().WhereEq("id", item.ProductID).Update(ctx, db.Values{"cost_price": item.UnitCost}); err != nil {
				return err
			}
		}

		if err := model.Update(ctx, order, db.Values{
			"status":      models.PurchaseOrderReceived,
			"received_at": date.Now(ctx),
		}); err != nil {
			return err
		}

		return Log(ctx, "purchase_order.received", "purchase_order", order.ID, "Received purchase order %s", orderNumber(order))
	})
}

func replaceLines(ctx context.Context, order *models.PurchaseOrder, lines []PurchaseOrderLine) error {
	if _, err := model.Query[models.PurchaseOrderItem]().WhereEq("purchase_order_id", order.ID).Delete(ctx); err != nil {
		return err
	}

	items := make([]models.PurchaseOrderItem, 0, len(lines))
	for _, line := range lines {
		items = append(items, models.PurchaseOrderItem{
			PurchaseOrderID: order.ID,
			ProductID:       line.ProductID,
			Quantity:        line.Quantity,
			UnitCost:        line.UnitCost,
		})
	}

	return model.CreateMany(ctx, items)
}

func orderNumber(order *models.PurchaseOrder) string {
	if order.Number == nil {
		return fmt.Sprintf("#%d", order.ID)
	}

	return *order.Number
}
