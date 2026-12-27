package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheAdminLoginPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/admin/login").AssertOK().AssertInertia("Admin/Login")
}

func TestAnAdministratorCanSignInAndSignOut(t *testing.T) {
	client := tests.New(t)
	password := "an admin test passphrase"

	client.Command("admin:create",
		laraveltest.Answer("Admin name", "PhotoKiosk Admin"),
		laraveltest.Answer("Admin email address", "Admin@Example.com"),
		laraveltest.Answer("Admin password (at least 15 characters)", password),
		laraveltest.Answer("Confirm admin password", password),
	).AssertSuccessful()
	client.AssertDatabaseHas("users", db.Values{"email": "admin@example.com", "is_admin": true})

	client.Get("/admin").AssertRedirect("/admin/login")
	client.From("/admin/login").Post("/admin/login", url.Values{
		"email":    {"ADMIN@example.com"},
		"password": {password},
	}).AssertRedirect("/admin").AssertOK().AssertInertia("Admin/Dashboard")
	client.Get("/admin").AssertOK().AssertInertia("Admin/Dashboard")
	client.Get("/admin/login").AssertRedirect("/admin")

	client.From("/admin").Post("/admin/logout", nil).AssertRedirect("/admin/login")
	client.Get("/admin").AssertRedirect("/admin/login")
}

func TestAdministratorWithMixedCaseStoredEmailCanSignIn(t *testing.T) {
	for _, email := range []string{"admin@example.com", "Admin@example.com", "ADMIN@example.com"} {
		t.Run(email, func(t *testing.T) {
			client := tests.New(t)
			password := "an admin test passphrase"
			hashed, err := hash.Make(client.Context(), password)
			if err != nil {
				t.Fatal(err)
			}
			admin := client.Create(factories.User, func(user *models.User) {
				user.Email = "Admin@example.com"
				user.Password = hashed
				user.IsAdmin = true
			})

			client.From("/admin/login").Post("/admin/login", url.Values{
				"email":    {email},
				"password": {password},
			}).AssertRedirect("/admin").AssertOK().AssertInertia("Admin/Dashboard")
			client.Get("/admin").AssertOK().AssertInertia("Admin/Dashboard")
			client.AssertDatabaseHas("users", db.Values{"id": admin.ID, "email": "Admin@example.com"})
		})
	}
}

func TestAdminCreationEnforcesMinimumPasswordLength(t *testing.T) {
	for _, test := range []struct {
		name     string
		password string
		valid    bool
	}{
		{name: "14 characters", password: "12345678901234"},
		{name: "15 characters", password: "123456789012345", valid: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			client := tests.New(t)

			result := client.Command("admin:create",
				laraveltest.Answer("Admin name", "PhotoKiosk Admin"),
				laraveltest.Answer("Admin email address", "admin@example.com"),
				laraveltest.Answer("Admin password (at least 15 characters)", test.password),
				laraveltest.Answer("Confirm admin password", test.password),
			)
			if test.valid {
				result.AssertSuccessful()
				client.AssertDatabaseHas("users", db.Values{"email": "admin@example.com", "is_admin": true})
				return
			}

			result.AssertFailed().AssertErrorOutputContains("at least 15 characters")
			client.AssertDatabaseMissing("users", db.Values{"email": "admin@example.com"})
		})
	}
}

func TestInvalidAdminCredentialsReturnTheSameError(t *testing.T) {
	client := tests.New(t)
	password := "a valid test passphrase"
	hashed, err := hash.Make(client.Context(), password)
	if err != nil {
		t.Fatal(err)
	}
	admin := client.Create(factories.User, func(user *models.User) {
		user.Email = "Admin@example.com"
		user.Password = hashed
		user.IsAdmin = true
	})
	member := client.Create(factories.User, func(user *models.User) {
		user.Email = "Member@example.com"
		user.Password = hashed
	})

	for _, attempt := range []struct {
		name     string
		email    string
		password string
	}{
		{name: "wrong password", email: admin.Email, password: "incorrect password"},
		{name: "unknown email", email: "unknown@example.com", password: password},
		{name: "regular account", email: member.Email, password: password},
	} {
		t.Log(attempt.name)
		client.From("/admin/login").Post("/admin/login", url.Values{
			"email":    {attempt.email},
			"password": {attempt.password},
		}).AssertRedirectBackWithErrors("credentials").AssertInertia("Admin/Login").
			AssertProp("errors.credentials", "The email address or password is incorrect.")
		client.Get("/admin").AssertRedirect("/admin/login")
	}

	client.ActingAs(&member).Get("/admin").AssertStatus(http.StatusForbidden)
}

func TestAdminLoginValidatesTheSubmittedFields(t *testing.T) {
	client := tests.New(t)

	client.From("/admin/login").Post("/admin/login", url.Values{"email": {"invalid"}}).
		AssertRedirectBackWithErrors("email", "password")
}

func TestAdminLoginThrottlesRepeatedAttemptsAcrossAddresses(t *testing.T) {
	client := tests.New(t).Freeze()
	for range 5 {
		client.From("/admin/login").Post("/admin/login", url.Values{
			"email":    {"admin@example.com"},
			"password": {"incorrect password"},
		}).AssertRedirectBackWithErrors("credentials")
	}

	otherAddress := client.WithIP("203.0.113.7").From("/admin/login")
	otherAddress.Post("/admin/login", url.Values{
		"email":    {"ADMIN@example.com"},
		"password": {"incorrect password"},
	}).AssertRedirectBackWithErrors("credentials").AssertInertia("Admin/Login").
		AssertProp("errors.credentials", "Too many sign-in attempts. Try again in 12 seconds.")

	client.Travel(12*time.Second).From("/admin/login").Post("/admin/login", url.Values{
		"email":    {"admin@example.com"},
		"password": {"incorrect password"},
	}).AssertRedirectBackWithErrors("credentials").AssertInertia("Admin/Login").
		AssertProp("errors.credentials", "The email address or password is incorrect.")
}

func TestSuccessfulAdminLoginClearsTheEmailRateLimit(t *testing.T) {
	client := tests.New(t).Freeze()
	password := "an admin test passphrase"
	hashed, err := hash.Make(client.Context(), password)
	if err != nil {
		t.Fatal(err)
	}
	client.Create(factories.User, func(user *models.User) {
		user.Email = "Admin@example.com"
		user.Password = hashed
		user.IsAdmin = true
	})

	for range 4 {
		client.From("/admin/login").Post("/admin/login", url.Values{
			"email":    {"admin@example.com"},
			"password": {"incorrect password"},
		}).AssertRedirectBackWithErrors("credentials")
	}
	client.From("/admin/login").Post("/admin/login", url.Values{
		"email":    {"ADMIN@example.com"},
		"password": {password},
	}).AssertRedirect("/admin").AssertInertia("Admin/Dashboard")
	client.Post("/admin/logout", nil).AssertRedirect("/admin/login")

	otherAddress := client.WithIP("203.0.113.7").From("/admin/login")
	for range 5 {
		otherAddress.Post("/admin/login", url.Values{
			"email":    {"admin@example.com"},
			"password": {"incorrect password"},
		}).AssertRedirectBackWithErrors("credentials").AssertInertia("Admin/Login").
			AssertProp("errors.credentials", "The email address or password is incorrect.")
	}
	otherAddress.Post("/admin/login", url.Values{
		"email":    {"admin@example.com"},
		"password": {"incorrect password"},
	}).AssertRedirectBackWithErrors("credentials").AssertInertia("Admin/Login").
		AssertProp("errors.credentials", "Too many sign-in attempts. Try again in 12 seconds.")
}

func TestSuccessfulAdminLoginPreservesTheIPRateLimit(t *testing.T) {
	client := tests.New(t).Freeze()
	password := "an admin test passphrase"
	hashed, err := hash.Make(client.Context(), password)
	if err != nil {
		t.Fatal(err)
	}
	client.Create(factories.User, func(user *models.User) {
		user.Email = "admin@example.com"
		user.Password = hashed
		user.IsAdmin = true
	})

	for attempt := range 29 {
		client.From("/admin/login").Post("/admin/login", url.Values{
			"email":    {fmt.Sprintf("unknown-%d@example.com", attempt)},
			"password": {"incorrect password"},
		}).AssertRedirectBackWithErrors("credentials")
	}
	client.From("/admin/login").Post("/admin/login", url.Values{
		"email":    {"admin@example.com"},
		"password": {password},
	}).AssertRedirect("/admin").AssertInertia("Admin/Dashboard")
	client.Post("/admin/logout", nil).AssertRedirect("/admin/login")

	client.From("/admin/login").Post("/admin/login", url.Values{
		"email":    {"admin@example.com"},
		"password": {password},
	}).AssertRedirectBackWithErrors("credentials").AssertInertia("Admin/Login").
		AssertProp("errors.credentials", "Too many sign-in attempts. Try again in 2 seconds.")
	client.Get("/admin").AssertRedirect("/admin/login")
}

func TestRejectedAdminLoginPreservesTheEmailRateLimit(t *testing.T) {
	for _, attempt := range []struct {
		name     string
		isAdmin  bool
		password string
	}{
		{name: "wrong password", isAdmin: true, password: "incorrect password"},
		{name: "regular account", password: "an admin test passphrase"},
	} {
		t.Run(attempt.name, func(t *testing.T) {
			client := tests.New(t).Freeze()
			hashed, err := hash.Make(client.Context(), "an admin test passphrase")
			if err != nil {
				t.Fatal(err)
			}
			client.Create(factories.User, func(user *models.User) {
				user.Email = "Admin@example.com"
				user.Password = hashed
				user.IsAdmin = attempt.isAdmin
			})

			for range 5 {
				client.From("/admin/login").Post("/admin/login", url.Values{
					"email":    {"ADMIN@example.com"},
					"password": {attempt.password},
				}).AssertRedirectBackWithErrors("credentials").AssertInertia("Admin/Login").
					AssertProp("errors.credentials", "The email address or password is incorrect.")
			}
			client.WithIP("203.0.113.7").From("/admin/login").Post("/admin/login", url.Values{
				"email":    {"admin@example.com"},
				"password": {attempt.password},
			}).AssertRedirectBackWithErrors("credentials").AssertInertia("Admin/Login").
				AssertProp("errors.credentials", "Too many sign-in attempts. Try again in 12 seconds.")
			client.Get("/admin").AssertRedirect("/admin/login")
		})
	}
}

func TestAdminLoginGroupsIPv6AddressesByNetwork(t *testing.T) {
	client := tests.New(t).Freeze()
	attempt := func(ip string, n int) *webtest.Response {
		return client.WithIP(ip).From("/admin/login").Post("/admin/login", url.Values{
			"email":    {fmt.Sprintf("visitor-%d@example.com", n)},
			"password": {"invalid password"},
		})
	}
	for i := range 30 {
		attempt("2001:db8:1::1", i).AssertRedirectBackWithErrors("credentials")
	}
	attempt("2001:db8:1::2", 30).AssertInertia("Admin/Login").AssertProp("errors.credentials", "Too many sign-in attempts. Try again in 2 seconds.")
	attempt("2001:db8:2::1", 31).AssertInertia("Admin/Login").AssertProp("errors.credentials", "The email address or password is incorrect.")
}
