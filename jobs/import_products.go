package jobs

import (
	"context"
	"fmt"

	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/actions"
	"app/models"
)

// ImportProducts reads an uploaded CSV from the default disk, imports it, and removes the file.
type ImportProducts struct {
	Path   string
	UserID int64
}

func (j ImportProducts) Handle(ctx context.Context) error {
	user, err := model.Find[models.User](ctx, j.UserID)
	if err != nil {
		return err
	}

	file, err := storage.ReadStream(ctx, j.Path)
	if err != nil {
		return fmt.Errorf("open import: %w", err)
	}
	defer file.Close()

	if _, err := actions.ImportProducts(ctx, &user, file); err != nil {
		return err
	}

	return storage.Delete(ctx, j.Path)
}
