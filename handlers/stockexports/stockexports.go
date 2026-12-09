package stockexports

import (
	"encoding/csv"
	"strconv"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	var export strings.Builder
	rows := csv.NewWriter(&export)
	_ = rows.Write([]string{"warehouse_code", "warehouse", "sku", "product", "quantity", "unit_cost", "value"})

	query := model.Query[models.StockLevel]().With("warehouse", "product").OrderBy("warehouse_id").OrderBy("product_id").OrderBy("id")
	for levels, err := range query.Chunk(r, 500) {
		if err != nil {
			return web.Fail(err)
		}

		for _, level := range levels {
			_ = rows.Write([]string{
				level.Warehouse.Code,
				level.Warehouse.Name,
				level.Product.SKU,
				level.Product.Name,
				strconv.FormatInt(level.Quantity, 10),
				level.Product.CostPrice.String(),
				level.Product.CostPrice.Mul(numeric.FromInt(level.Quantity)).String(),
			})
		}
	}
	rows.Flush()
	if err := rows.Error(); err != nil {
		return web.Fail(err)
	}

	return web.Attachment("stock-"+date.Now(r).Format("2006-01-02")+".csv", strings.NewReader(export.String()))
}
