package actions

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var ErrInsufficientStock = errors.New("there isn't enough stock in this warehouse")

// Movement is one change to a product's stock in a warehouse. Quantity is signed: positive adds stock.
type Movement struct {
	ProductID       int64
	WarehouseID     int64
	Type            models.MovementType
	Quantity        int64
	Reference       *string
	Note            *string
	PurchaseOrderID *int64
}

// RecordMovement applies a movement to the warehouse's stock level and keeps the movement as its record.
func RecordMovement(ctx context.Context, user *models.User, m Movement) (models.StockMovement, error) {
	var movement models.StockMovement

	err := db.Transaction(ctx, func(ctx context.Context) error {
		balance, err := adjustLevel(ctx, m.ProductID, m.WarehouseID, m.Quantity)
		if err != nil {
			return err
		}

		movement = models.StockMovement{
			ProductID:       m.ProductID,
			WarehouseID:     m.WarehouseID,
			PurchaseOrderID: m.PurchaseOrderID,
			Type:            m.Type,
			Quantity:        m.Quantity,
			BalanceAfter:    balance,
			Reference:       m.Reference,
			Note:            m.Note,
		}
		if user != nil {
			movement.UserID = &user.ID
		}

		return model.Create(ctx, &movement)
	})
	if err != nil {
		return movement, fmt.Errorf("record stock movement: %w", err)
	}

	return movement, nil
}

// Transfer moves stock between two warehouses as a pair of movements that share a reference.
func Transfer(ctx context.Context, user *models.User, productID, fromID, toID, quantity int64, note *string) (string, error) {
	reference := "TRF-" + strings.ToUpper(strconv.FormatInt(date.Now(ctx).UnixNano(), 36))

	err := db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := RecordMovement(ctx, user, Movement{
			ProductID:   productID,
			WarehouseID: fromID,
			Type:        models.MovementTransferOut,
			Quantity:    -quantity,
			Reference:   &reference,
			Note:        note,
		}); err != nil {
			return err
		}

		_, err := RecordMovement(ctx, user, Movement{
			ProductID:   productID,
			WarehouseID: toID,
			Type:        models.MovementTransferIn,
			Quantity:    quantity,
			Reference:   &reference,
			Note:        note,
		})

		return err
	})
	if err != nil {
		return "", err
	}

	return reference, nil
}

func adjustLevel(ctx context.Context, productID, warehouseID, change int64) (int64, error) {
	level, _, err := model.FirstOrCreate[models.StockLevel](ctx,
		db.Values{"product_id": productID, "warehouse_id": warehouseID},
		db.Values{"quantity": 0},
	)
	if err != nil {
		return 0, err
	}

	current, err := model.Query[models.StockLevel]().WhereEq("id", level.ID).LockForUpdate().Value[int64](ctx, "quantity")
	if err != nil {
		return 0, err
	}

	balance := current + change
	if balance < 0 {
		return 0, ErrInsufficientStock
	}

	if err := model.Update(ctx, &level, db.Values{"quantity": balance}); err != nil {
		return 0, err
	}

	return balance, nil
}
