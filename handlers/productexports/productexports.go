package productexports

import (
	"encoding/csv"
	"strconv"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/handlers/products"
)

func Show(r *web.Request) *web.Response {
	filters, err := r.Query[products.Filters]()
	if err != nil {
		return web.Fail(err)
	}

	var export strings.Builder
	rows := csv.NewWriter(&export)
	_ = rows.Write([]string{"sku", "barcode", "name", "category", "unit", "cost_price", "sale_price", "reorder_level", "on_hand", "active"})

	query := products.Search(filters).With("category", "unit").WithSum("stock_levels", "quantity").OrderBy("name").OrderBy("id")
	for list, err := range query.Chunk(r, 500) {
		if err != nil {
			return web.Fail(err)
		}

		for _, product := range list {
			category := ""
			if product.Category != nil {
				category = product.Category.Name
			}
			var onHand int64
			if product.OnHand != nil {
				onHand = *product.OnHand
			}

			_ = rows.Write([]string{
				product.SKU,
				deref(product.Barcode),
				product.Name,
				category,
				product.Unit.Abbreviation,
				product.CostPrice.String(),
				product.SalePrice.String(),
				strconv.FormatInt(product.ReorderLevel, 10),
				strconv.FormatInt(onHand, 10),
				strconv.FormatBool(product.IsActive),
			})
		}
	}
	rows.Flush()
	if err := rows.Error(); err != nil {
		return web.Fail(err)
	}

	return web.Attachment("products-"+date.Now(r).Format("2006-01-02")+".csv", strings.NewReader(export.String()))
}

func deref(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}
