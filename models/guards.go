package models

import (
	"context"
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// InUseError stops a delete that would orphan stock history or other records.
type InUseError struct {
	Reason string
}

func (e *InUseError) Error() string {
	return e.Reason
}

var ErrPurchaseOrderLocked = errors.New("this purchase order can no longer be changed")

func (u *Unit) Deleting(ctx context.Context) error {
	return refuseIf(ctx, model.Query[Product]().WhereEq("unit_id", u.ID).Exists,
		"This unit is used by products. Change those products first.")
}

func (s *Supplier) Deleting(ctx context.Context) error {
	return refuseIf(ctx, model.Query[PurchaseOrder]().WhereEq("supplier_id", s.ID).Exists,
		"This supplier has purchase orders, so it can't be deleted.")
}

func (w *Warehouse) Deleting(ctx context.Context) error {
	const reason = "This warehouse has stock history, so it can't be deleted."
	if err := refuseIf(ctx, model.Query[StockMovement]().WhereEq("warehouse_id", w.ID).Exists, reason); err != nil {
		return err
	}

	return refuseIf(ctx, model.Query[PurchaseOrder]().WhereEq("warehouse_id", w.ID).Exists, reason)
}

func (p *Product) Deleting(ctx context.Context) error {
	const reason = "This product has stock history. Mark it inactive instead of deleting it."
	if err := refuseIf(ctx, model.Query[StockMovement]().WhereEq("product_id", p.ID).Exists, reason); err != nil {
		return err
	}

	return refuseIf(ctx, model.Query[PurchaseOrderItem]().WhereEq("product_id", p.ID).Exists, reason)
}

// Received and cancelled orders are a permanent record, and only drafts may be thrown away.
func (o *PurchaseOrder) Updating(ctx context.Context, values db.Values) error {
	if o.Status == PurchaseOrderReceived || o.Status == PurchaseOrderCancelled {
		return ErrPurchaseOrderLocked
	}

	return nil
}

func (o *PurchaseOrder) Deleting(ctx context.Context) error {
	if !o.IsDraft() {
		return ErrPurchaseOrderLocked
	}

	return nil
}

func refuseIf(ctx context.Context, exists func(context.Context) (bool, error), reason string) error {
	found, err := exists(ctx)
	if err != nil {
		return err
	}
	if found {
		return &InUseError{Reason: reason}
	}

	return nil
}
