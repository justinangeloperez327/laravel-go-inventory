package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// User makes a staff member whose password is "password".
var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		Name:            fake.Name(),
		Email:           fake.Unique().Email(),
		Role:            models.RoleStaff,
		EmailVerifiedAt: new(fake.Now()),
		Password:        fake.Password(),
	}
})

var (
	Admin   = User.State(WithRole(models.RoleAdmin))
	Manager = User.State(WithRole(models.RoleManager))
)

func WithRole(role models.Role) func(*factory.Faker, *models.User) {
	return func(_ *factory.Faker, user *models.User) {
		user.Role = role
	}
}

func Unverified(_ *factory.Faker, user *models.User) {
	user.EmailVerifiedAt = nil
}
