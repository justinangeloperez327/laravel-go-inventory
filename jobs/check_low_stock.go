package jobs

import (
	"context"

	"app/actions"
)

type CheckLowStock struct{}

func (CheckLowStock) Handle(ctx context.Context) error {
	_, err := actions.AlertLowStock(ctx)

	return err
}
