package models

import (
	"time"

	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

type Category struct {
	ID            int64     `json:"id"`
	Name          string    `json:"name"`
	Description   *string   `json:"description"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	Products      []Product `json:"products,omitzero" model:"has_many"`
	ProductsCount *int      `json:"products_count,omitzero" model:"count"`
}

type Unit struct {
	ID            int64     `json:"id"`
	Name          string    `json:"name"`
	Abbreviation  string    `json:"abbreviation"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	Products      []Product `json:"products,omitzero" model:"has_many"`
	ProductsCount *int      `json:"products_count,omitzero" model:"count"`
}

type Supplier struct {
	ID                  int64           `json:"id"`
	Name                string          `json:"name"`
	ContactName         *string         `json:"contact_name"`
	Email               *string         `json:"email"`
	Phone               *string         `json:"phone"`
	Address             *string         `json:"address"`
	Notes               *string         `json:"notes"`
	CreatedAt           time.Time       `json:"created_at"`
	UpdatedAt           time.Time       `json:"updated_at"`
	Products            []Product       `json:"products,omitzero" model:"has_many"`
	PurchaseOrders      []PurchaseOrder `json:"purchase_orders,omitzero" model:"has_many"`
	ProductsCount       *int            `json:"products_count,omitzero" model:"count"`
	PurchaseOrdersCount *int            `json:"purchase_orders_count,omitzero" model:"count"`
}

type Warehouse struct {
	ID          int64        `json:"id"`
	Code        string       `json:"code"`
	Name        string       `json:"name"`
	Address     *string      `json:"address"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
	StockLevels []StockLevel `json:"stock_levels,omitzero" model:"has_many"`
	OnHand      *int64       `json:"on_hand,omitzero" model:"sum=stock_levels.quantity"`
}

type Product struct {
	ID           int64           `json:"id"`
	SKU          string          `json:"sku" db:"sku"`
	Barcode      *string         `json:"barcode"`
	Name         string          `json:"name"`
	Description  *string         `json:"description"`
	CategoryID   *int64          `json:"category_id"`
	UnitID       int64           `json:"unit_id"`
	SupplierID   *int64          `json:"supplier_id"`
	CostPrice    numeric.Decimal `json:"cost_price"`
	SalePrice    numeric.Decimal `json:"sale_price"`
	ReorderLevel int64           `json:"reorder_level"`
	IsActive     bool            `json:"is_active"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`

	Category    *Category    `json:"category,omitzero" model:"belongs_to"`
	Unit        *Unit        `json:"unit,omitzero" model:"belongs_to"`
	Supplier    *Supplier    `json:"supplier,omitzero" model:"belongs_to"`
	StockLevels []StockLevel `json:"stock_levels,omitzero" model:"has_many"`
	OnHand      *int64       `json:"on_hand,omitzero" model:"sum=stock_levels.quantity"`
}

// LowStock keeps products with a reorder level whose total stock has fallen to or below it.
func LowStock(q *model.Builder[Product]) *model.Builder[Product] {
	return q.WhereGt("reorder_level", 0).
		WhereRaw("coalesce((select sum(stock_levels.quantity) from stock_levels where stock_levels.product_id = products.id), 0) <= products.reorder_level")
}

func Active(q *model.Builder[Product]) *model.Builder[Product] {
	return q.WhereEq("is_active", true)
}
