package actions

import (
	"context"
	"fmt"

	"go.laravel.com/model"

	"app/models"
)

// Log records who did what in the activity log. The user is passed in because jobs have no signed-in user...
func Log(ctx context.Context, user *models.User, action, subjectType string, subjectID int64, format string, args ...any) error {
	activity := models.Activity{
		Action:      action,
		Description: fmt.Sprintf(format, args...),
	}
	if user != nil {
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
