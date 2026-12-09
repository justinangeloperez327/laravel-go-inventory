package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

type StockLevel struct {
	ID          int64     `json:"id"`
	ProductID   int64     `json:"product_id"`
	WarehouseID int64     `json:"warehouse_id"`
	Quantity    int64     `json:"quantity"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Product   *Product   `json:"product,omitzero" model:"belongs_to"`
	Warehouse *Warehouse `json:"warehouse,omitzero" model:"belongs_to"`
}

type MovementType string

const (
	MovementReceipt     MovementType = "receipt"
	MovementIssue       MovementType = "issue"
	MovementAdjustment  MovementType = "adjustment"
	MovementTransferIn  MovementType = "transfer_in"
	MovementTransferOut MovementType = "transfer_out"
)

type StockMovement struct {
	ID              int64        `json:"id"`
	ProductID       int64        `json:"product_id"`
	WarehouseID     int64        `json:"warehouse_id"`
	UserID          *int64       `json:"user_id"`
	PurchaseOrderID *int64       `json:"purchase_order_id"`
	Type            MovementType `json:"type"`
	Quantity        int64        `json:"quantity"`
	BalanceAfter    int64        `json:"balance_after"`
	Reference       *string      `json:"reference"`
	Note            *string      `json:"note"`
	CreatedAt       time.Time    `json:"created_at"`
	UpdatedAt       time.Time    `json:"updated_at"`

	Product       *Product       `json:"product,omitzero" model:"belongs_to"`
	Warehouse     *Warehouse     `json:"warehouse,omitzero" model:"belongs_to"`
	User          *User          `json:"user,omitzero" model:"belongs_to"`
	PurchaseOrder *PurchaseOrder `json:"purchase_order,omitzero" model:"belongs_to"`
}

type PurchaseOrderStatus string

const (
	PurchaseOrderDraft     PurchaseOrderStatus = "draft"
	PurchaseOrderOrdered   PurchaseOrderStatus = "ordered"
	PurchaseOrderReceived  PurchaseOrderStatus = "received"
	PurchaseOrderCancelled PurchaseOrderStatus = "cancelled"
)

type PurchaseOrder struct {
	ID          int64               `json:"id"`
	Number      *string             `json:"number"`
	SupplierID  int64               `json:"supplier_id"`
	WarehouseID int64               `json:"warehouse_id"`
	UserID      *int64              `json:"user_id"`
	Status      PurchaseOrderStatus `json:"status" db:",default"`
	ExpectedOn  *date.Date          `json:"expected_on"`
	OrderedAt   *time.Time          `json:"ordered_at"`
	ReceivedAt  *time.Time          `json:"received_at"`
	Notes       *string             `json:"notes"`
	CreatedAt   time.Time           `json:"created_at"`
	UpdatedAt   time.Time           `json:"updated_at"`

	Supplier   *Supplier           `json:"supplier,omitzero" model:"belongs_to"`
	Warehouse  *Warehouse          `json:"warehouse,omitzero" model:"belongs_to"`
	User       *User               `json:"user,omitzero" model:"belongs_to"`
	Items      []PurchaseOrderItem `json:"items,omitzero" model:"has_many"`
	ItemsCount *int                `json:"items_count,omitzero" model:"count"`
}

func (o PurchaseOrder) IsDraft() bool {
	return o.Status == PurchaseOrderDraft
}

func (o PurchaseOrder) Total() numeric.Decimal {
	var total numeric.Decimal
	for _, item := range o.Items {
		total = total.Add(item.LineTotal())
	}

	return total
}

type PurchaseOrderItem struct {
	ID              int64           `json:"id"`
	PurchaseOrderID int64           `json:"purchase_order_id"`
	ProductID       int64           `json:"product_id"`
	Quantity        int64           `json:"quantity"`
	UnitCost        numeric.Decimal `json:"unit_cost"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`

	PurchaseOrder *PurchaseOrder `json:"purchase_order,omitzero" model:"belongs_to"`
	Product       *Product       `json:"product,omitzero" model:"belongs_to"`
}

func (i PurchaseOrderItem) LineTotal() numeric.Decimal {
	return i.UnitCost.Mul(numeric.FromInt(i.Quantity))
}

type Activity struct {
	ID          int64     `json:"id"`
	UserID      *int64    `json:"user_id"`
	Action      string    `json:"action"`
	SubjectType *string   `json:"subject_type"`
	SubjectID   *int64    `json:"subject_id"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

func (Activity) TableName() string {
	return "activities"
}
