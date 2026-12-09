package stockmovements

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Filters struct {
	ProductID   *int64 `json:"product_id"`
	WarehouseID *int64 `json:"warehouse_id"`
	Type        string `json:"type"`
	Reference   string `json:"reference"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Type, rule.In(
		"",
		models.MovementReceipt,
		models.MovementIssue,
		models.MovementAdjustment,
		models.MovementTransferIn,
		models.MovementTransferOut,
	)))
}

type MovementForm struct {
	ProductID   int64               `json:"product_id"`
	WarehouseID int64               `json:"warehouse_id"`
	Type        models.MovementType `json:"type"`
	Quantity    int64               `json:"quantity"`
	Reference   *string             `json:"reference"`
	Note        *string             `json:"note"`
}

func (f *MovementForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ProductID, rule.Required, model.Exists[models.Product]()),
		rule.Field(&f.WarehouseID, rule.Required, model.Exists[models.Warehouse]()),
		rule.Field(&f.Type, rule.Required, rule.In(models.MovementReceipt, models.MovementIssue, models.MovementAdjustment)),
		rule.Field(&f.Quantity,
			rule.Required,
			rule.When(f.Type == models.MovementAdjustment, rule.NotIn(0)),
			rule.When(f.Type != models.MovementAdjustment, rule.Min(1)),
		),
		rule.Field(&f.Reference, rule.Max(64)),
		rule.Field(&f.Note, rule.Max(1000)),
	)
}

func (f MovementForm) Authorize(r *web.Request) error {
	return auth.Authorize(r, models.MoveStock())
}

// change turns the form's quantity into the signed change to stock.
func (f MovementForm) change() int64 {
	if f.Type == models.MovementIssue {
		return -f.Quantity
	}

	return f.Quantity
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	movements, err := model.Query[models.StockMovement]().
		With("product", "warehouse", "user").
		When(filters.ProductID != nil, func(q *model.Builder[models.StockMovement]) *model.Builder[models.StockMovement] {
			return q.WhereEq("product_id", *filters.ProductID)
		}).
		When(filters.WarehouseID != nil, func(q *model.Builder[models.StockMovement]) *model.Builder[models.StockMovement] {
			return q.WhereEq("warehouse_id", *filters.WarehouseID)
		}).
		When(filters.Type != "", func(q *model.Builder[models.StockMovement]) *model.Builder[models.StockMovement] {
			return q.WhereEq("type", filters.Type)
		}).
		When(filters.Reference != "", func(q *model.Builder[models.StockMovement]) *model.Builder[models.StockMovement] {
			return q.WhereLike("reference", "%"+filters.Reference+"%", false)
		}).
		OrderByDesc("id").
		Paginate(r, r.Page(30))
	if err != nil {
		return web.Fail(err)
	}

	options, err := Options(r)
	if err != nil {
		return web.Fail(err)
	}
	options["movements"] = movements
	options["filters"] = filters

	return inertia.Render("StockMovements/Index", options)
}

type CreateQuery struct {
	Type        string `json:"type"`
	ProductID   *int64 `json:"product_id"`
	WarehouseID *int64 `json:"warehouse_id"`
}

func Create(r *web.Request) *web.Response {
	query, err := r.Query[CreateQuery]()
	if err != nil {
		return web.Fail(err)
	}

	options, err := Options(r)
	if err != nil {
		return web.Fail(err)
	}
	options["defaults"] = query

	return inertia.Render("StockMovements/Create", options)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[MovementForm]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if form.Type == models.MovementAdjustment {
		if err := auth.Authorize(r, models.ManageInventory()); err != nil {
			return web.Fail(err)
		}
	}

	movement, err := actions.RecordMovement(r, user, actions.Movement{
		ProductID:   form.ProductID,
		WarehouseID: form.WarehouseID,
		Type:        form.Type,
		Quantity:    form.change(),
		Reference:   form.Reference,
		Note:        form.Note,
	})
	if errors.Is(err, actions.ErrInsufficientStock) {
		return web.Invalid("quantity", "There isn't enough stock in this warehouse.")
	}
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", fmt.Sprintf("Stock updated. New balance: %d.", movement.BalanceAfter))

	return web.RedirectRoute("products.show", "product", form.ProductID)
}

// Options lists the products and warehouses that stock forms and filters choose from.
func Options(ctx context.Context) (inertia.Props, error) {
	products, err := model.Query[models.Product]().Scope(models.Active).With("unit").OrderBy("name").Get(ctx)
	if err != nil {
		return nil, err
	}

	warehouses, err := model.Query[models.Warehouse]().OrderBy("name").Get(ctx)
	if err != nil {
		return nil, err
	}

	return inertia.Props{"products": products, "warehouses": warehouses}, nil
}
