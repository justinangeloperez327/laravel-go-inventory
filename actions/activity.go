package actions

import (
	"context"
	"fmt"

	"go.laravel.com/model"

	"app/models"
)

// Log records what the current user did in the activity log. Jobs attach their user with auth.WithUser.
func Log(ctx context.Context, action, subjectType string, subjectID int64, format string, args ...any) error {
	activity := models.Activity{
		Action:      action,
		Description: fmt.Sprintf(format, args...),
	}
	if user := models.CurrentUser(ctx); user != nil {
		activity.UserID = &user.ID
	}
	if subjectType != "" {
		activity.SubjectType = &subjectType
		activity.SubjectID = &subjectID
	}

	if err := model.Create(ctx, &activity); err != nil {
		return fmt.Errorf("log activity: %w", err)
	}

	return nil
}
