package listeners

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

// audit records a model's writes in the activity log. The listeners run at dispatch, so a log
// entry commits or rolls back with the write it describes.
func audit[M models.Audited]() []laravel.Listener {
	return []laravel.Listener{
		laravel.ListenAtDispatch(func(ctx context.Context, e model.Created[M]) error {
			return record(ctx, e.Model, "created", "Created")
		}),
		laravel.ListenAtDispatch(func(ctx context.Context, e model.Updated[M]) error {
			return record(ctx, e.Model, "updated", "Updated")
		}),
		laravel.ListenAtDispatch(func(ctx context.Context, e model.Deleted[M]) error {
			return record(ctx, e.Model, "deleted", "Deleted")
		}),
	}
}

func record(ctx context.Context, subject models.Audited, verb, past string) error {
	kind, id, label := subject.AuditSubject()

	return actions.Log(ctx, kind+"."+verb, kind, id, "%s %s %s", past, kind, label)
}
