package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/mail"
)

type Role string

const (
	RoleAdmin   Role = "admin"
	RoleManager Role = "manager"
	RoleStaff   Role = "staff"
)

var Roles = []Role{RoleAdmin, RoleManager, RoleStaff}

type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	Role            Role       `json:"role" db:",default"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: u.Email}
}

func (u User) IsAdmin() bool {
	return u.Role == RoleAdmin
}

func (u User) CanManageInventory() bool {
	return u.Role == RoleAdmin || u.Role == RoleManager
}

// CurrentUser returns the signed-in user, or nil where nobody is: a guest, or a job that
// wasn't given one with auth.WithUser.
func CurrentUser(ctx context.Context) *User {
	if auth.ID(ctx) == "" {
		return nil
	}

	return auth.User[User](ctx)
}

// ManageInventory covers the catalog, warehouses, suppliers, purchasing, imports, and the activity log.
func ManageInventory() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.CanManageInventory())
	}
}

// MoveStock lets every signed-in role receive, issue, adjust, and transfer stock.
func MoveStock() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.Role == RoleAdmin || user.Role == RoleManager || user.Role == RoleStaff)
	}
}

func ManageUsers() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsAdmin())
	}
}

func DeleteUser(target *User) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if !user.IsAdmin() {
			return auth.Deny("Only administrators can remove users.")
		}
		if user.ID == target.ID {
			return auth.Deny("You can't remove your own account.")
		}

		return nil
	}
}
