package feature_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestGuestsAreRedirectedToLogin(t *testing.T) {
	client := tests.New(t)

	client.Get("/dashboard").AssertRedirect("/login")
	client.Get("/").AssertRedirect("/dashboard")
}

func TestTheLoginPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertOK().AssertInertia("auth/Login")
}

func TestUsersCanLogIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user)
}

func TestUsersCannotLogInWithAWrongPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"wrong"}}).
		AssertRedirectBackWithErrors("email").
		AssertGuest()
}

func TestLoginAttemptsAreRateLimited(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	wrong := url.Values{"email": {user.Email}, "password": {"wrong"}}

	for range 5 {
		client.From("/login").Post("/login", wrong).AssertInvalid("email")
	}

	client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertInvalidMessage("email", "Too many login attempts").
		AssertGuest()
}

func TestUsersCanLogOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Post("/logout", nil).AssertRedirect("/login").AssertGuest()
}

func TestUsersCanUpdateTheirProfile(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/settings/profile/edit").AssertOK().AssertInertia("Settings/Profile")
	client.ActingAs(&user).Put("/settings/profile", url.Values{"name": {"Renamed"}, "email": {"Renamed@Example.com"}}).
		AssertValid()

	client.AssertDatabaseHas("users", map[string]any{"id": user.ID, "name": "Renamed", "email": "renamed@example.com"})
}

func TestUsersCanChangeTheirPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/settings/password/edit").Put("/settings/password", url.Values{
		"current_password":      {"wrong"},
		"password":              {"new-password-123"},
		"password_confirmation": {"new-password-123"},
	}).AssertInvalid("current_password")

	client.ActingAs(&user).Put("/settings/password", url.Values{
		"current_password":      {"password"},
		"password":              {"new-password-123"},
		"password_confirmation": {"new-password-123"},
	}).AssertValid()

	client.NewBrowser().Post("/login", url.Values{"email": {user.Email}, "password": {"new-password-123"}}).AssertAuthenticated()
}
