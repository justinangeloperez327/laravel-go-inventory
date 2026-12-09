package feature_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAdminsCanAddUsers(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.Admin)

	client.ActingAs(&admin).Get("/users/create").AssertOK().AssertInertia("Users/Form").AssertProp("roles", models.Roles)
	client.ActingAs(&admin).Post("/users", url.Values{
		"name":                  {"Sam"},
		"email":                 {"Sam@Example.com"},
		"role":                  {"manager"},
		"password":              {"secret-pass-1"},
		"password_confirmation": {"secret-pass-1"},
	}).AssertRedirect("/users")

	client.AssertDatabaseHas("users", map[string]any{"email": "sam@example.com", "role": "manager"})
	client.NewBrowser().Post("/login", url.Values{"email": {"sam@example.com"}, "password": {"secret-pass-1"}}).AssertAuthenticated()
}

func TestUsersNeedAKnownRole(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.Admin)

	client.ActingAs(&admin).From("/users/create").Post("/users", url.Values{
		"name": {"Sam"}, "email": {"sam@example.com"}, "role": {"owner"}, "password": {"secret-pass-1"}, "password_confirmation": {"secret-pass-1"},
	}).AssertInvalid("role")
}

func TestAdminsCanChangeRolesWithoutResettingPasswords(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.Admin)
	user := client.Create(factories.User)

	client.ActingAs(&admin).Put(path("/users/%d", user.ID), url.Values{
		"name": {user.Name}, "email": {user.Email}, "role": {"manager"},
	}).AssertRedirect("/users")

	client.AssertDatabaseHas("users", map[string]any{"id": user.ID, "role": "manager"})
	client.NewBrowser().Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertAuthenticated()
}

func TestAdminsCannotDemoteOrDeleteThemselves(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.Admin)

	client.ActingAs(&admin).From(path("/users/%d/edit", admin.ID)).Put(path("/users/%d", admin.ID), url.Values{
		"name": {admin.Name}, "email": {admin.Email}, "role": {"staff"},
	}).AssertInvalid("role")

	client.ActingAs(&admin).Delete(path("/users/%d", admin.ID)).AssertForbidden()
	client.AssertModelExists(&admin)
}

func TestAdminsCanDeleteOtherUsers(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.Admin)
	user := client.Create(factories.User)

	client.ActingAs(&admin).Delete(path("/users/%d", user.ID)).AssertRedirect("/users")
	client.AssertModelMissing(&user)
}
