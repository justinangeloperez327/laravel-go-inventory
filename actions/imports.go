package actions

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

// ProductImportColumns lists the CSV header an import reads. Only sku, name, and unit are required.
var ProductImportColumns = []string{"sku", "barcode", "name", "category", "unit", "cost_price", "sale_price", "reorder_level", "active"}

type ImportResult struct {
	Created int      `json:"created"`
	Updated int      `json:"updated"`
	Skipped int      `json:"skipped"`
	Errors  []string `json:"errors"`
}

// ImportProducts creates or updates a product for each CSV row, matching existing products by SKU.
// It logs one summary instead of an activity entry per row.
func ImportProducts(ctx context.Context, source io.Reader) (ImportResult, error) {
	var result ImportResult

	rows := csv.NewReader(source)
	rows.FieldsPerRecord = -1
	rows.TrimLeadingSpace = true

	header, err := rows.Read()
	if errors.Is(err, io.EOF) {
		return result, errors.New("the file is empty")
	}
	if err != nil {
		return result, fmt.Errorf("read header: %w", err)
	}

	columns := map[string]int{}
	for i, name := range header {
		columns[strings.ToLower(strings.TrimSpace(strings.TrimPrefix(name, "\ufeff")))] = i
	}
	for _, required := range []string{"sku", "name", "unit"} {
		if _, ok := columns[required]; !ok {
			return result, fmt.Errorf("the header has no %q column", required)
		}
	}

	line := 1
	for {
		record, err := rows.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		line++
		if err != nil {
			result.skip(line, err.Error())
			continue
		}

		row := func(name string) string {
			i, ok := columns[name]
			if !ok || i >= len(record) {
				return ""
			}

			return strings.TrimSpace(record[i])
		}

		created, err := importRow(event.Muted(ctx), row)
		if err != nil {
			result.skip(line, err.Error())
			continue
		}
		if created {
			result.Created++
		} else {
			result.Updated++
		}
	}

	err = Log(ctx, "product.imported", "", 0,
		"Imported products: %d created, %d updated, %d skipped", result.Created, result.Updated, result.Skipped)

	return result, err
}

func importRow(ctx context.Context, row func(string) string) (bool, error) {
	sku := strings.ToUpper(row("sku"))
	name := row("name")
	unitName := row("unit")
	if sku == "" || name == "" || unitName == "" {
		return false, errors.New("sku, name, and unit are required")
	}
	if len(sku) > 64 || len(name) > 255 {
		return false, errors.New("sku or name is too long")
	}

	// Blank optional cells leave an existing product's value as it is.
	values := db.Values{"name": name}
	for _, column := range []string{"cost_price", "sale_price"} {
		if value := row(column); value != "" {
			amount, err := money(value)
			if err != nil {
				return false, fmt.Errorf("%s: %w", column, err)
			}
			values[column] = amount
		}
	}
	if value := row("reorder_level"); value != "" {
		reorder, err := strconv.ParseInt(value, 10, 64)
		if err != nil || reorder < 0 {
			return false, errors.New("reorder_level must be a whole number of at least 0")
		}
		values["reorder_level"] = reorder
	}
	if value := row("active"); value != "" {
		active, ok := truth(value)
		if !ok {
			return false, errors.New("active must be yes or no")
		}
		values["is_active"] = active
	}
	if barcode := row("barcode"); barcode != "" {
		values["barcode"] = barcode
	}

	var created bool
	err := db.Transaction(ctx, func(ctx context.Context) error {
		unit, err := findOrCreateUnit(ctx, unitName)
		if err != nil {
			return err
		}

		values["unit_id"] = unit.ID
		if categoryName := row("category"); categoryName != "" {
			category, _, err := model.FirstOrCreate[models.Category](ctx, db.Values{"name": categoryName}, nil)
			if err != nil {
				return err
			}
			values["category_id"] = category.ID
		}

		_, created, err = model.UpdateOrCreate[models.Product](ctx, db.Values{"sku": sku}, values)

		return err
	})
	if db.IsUniqueViolation(err) {
		return false, errors.New("the barcode belongs to another product")
	}

	return created, err
}

func findOrCreateUnit(ctx context.Context, name string) (models.Unit, error) {
	unit, err := model.Query[models.Unit]().
		WhereGroup(func(q *model.Builder[models.Unit]) *model.Builder[models.Unit] {
			return q.WhereEq("abbreviation", name).OrWhereEq("name", name)
		}).
		First(ctx)
	if err == nil || !db.IsNotFound(err) {
		return unit, err
	}

	unit = models.Unit{Name: name, Abbreviation: name}
	err = model.Create(ctx, &unit)

	return unit, err
}

func money(value string) (numeric.Decimal, error) {
	amount, err := numeric.Parse(value)
	if err != nil || amount.Sign() < 0 {
		return numeric.Decimal{}, errors.New("must be an amount of at least 0")
	}

	return amount.Round(2), nil
}

func truth(value string) (bool, bool) {
	switch strings.ToLower(value) {
	case "1", "true", "yes", "y", "active":
		return true, true
	case "0", "false", "no", "n", "inactive":
		return false, true
	}

	return false, false
}

func (r *ImportResult) skip(line int, reason string) {
	r.Skipped++
	if len(r.Errors) < 20 {
		r.Errors = append(r.Errors, fmt.Sprintf("Line %d: %s", line, reason))
	}
}
