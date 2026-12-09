package productimports

import (
	"go.laravel.com/inertia"
	"go.laravel.com/queue"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/jobs"
	"app/models"
)

type ImportForm struct {
	File *web.Upload `json:"file"`
}

func (f *ImportForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.File, rule.Required, rule.Extensions("csv", "txt"), rule.Max(5120)),
	)
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Products/Import", inertia.Props{"columns": actions.ProductImportColumns})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ImportForm]()
	if err != nil {
		return web.Fail(err)
	}

	path, err := form.File.Store(r, storage.From(r), "imports")
	if err != nil {
		return web.Fail(err)
	}

	if _, err := queue.Dispatch(r, jobs.ImportProducts{Path: path, UserID: models.CurrentUser(r).ID}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Import started. The results will appear in the activity log.")

	return web.RedirectRoute("products.index")
}
