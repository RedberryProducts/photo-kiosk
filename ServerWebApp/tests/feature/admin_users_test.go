package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

const adminUsersPath = "/admin/users"

func TestAdministratorsCanManageAccountsThatUseTheExistingLogin(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, func(user *models.User) {
		user.Name = "Owner"
		user.IsAdmin = true
	})
	member := client.Create(factories.User)
	panel := inertiaAdmin(t, client.NewBrowser().ActingAs(&admin))
	panel.Get(adminUsersPath).AssertInertia("Admin/Users/Index").
		AssertProp("users.0.id", admin.ID).AssertPropMissing("users.1")
	panel.Get(adminUsersPath + "/create").AssertInertia("Admin/Users/Editor").AssertPropMissing("user")

	password := "first test passphrase"
	var userID int64
	panel.PostJSON(adminUsersPath, map[string]string{
		"name": "  Alex Admin  ", "email": "Alex@Example.com", "password": password, "password_confirmation": password,
	}).AssertRedirect(adminUsersPath).AssertInertia("Admin/Users/Index").
		AssertFlash("user_notice", "User created.").AssertProp("users.0.name", "Alex Admin").
		AssertProp("users.0.email", "alex@example.com").AssertPropMissing("users.0.password").
		AssertJSONPathWhere("props.users.0.id", func(id int64) bool { userID = id; return id > 0 })
	client.AssertDatabaseHas("users", db.Values{"id": userID, "is_admin": true})

	accountURL := fmt.Sprintf("%s/%d", adminUsersPath, userID)
	panel.Get(accountURL+"/edit").AssertInertia("Admin/Users/Editor").
		AssertProp("user.id", userID).AssertProp("can_delete", true).
		AssertPropMissing("user.password").AssertPropMissing("user.remember_token")
	panel.PutJSON(accountURL, map[string]string{"name": "Alex Updated", "email": "Updated@Example.com", "current_password": "password"}).
		AssertRedirect(adminUsersPath).AssertProp("users.0.name", "Alex Updated")

	credentials := url.Values{"email": {"updated@example.com"}, "password": {password}}
	newAdmin := client.NewBrowser().From("/admin/login")
	newAdmin.Post("/admin/login", credentials).AssertRedirect("/admin")
	newAdmin.Get(adminUsersPath).AssertOK().AssertInertia("Admin/Users/Index")

	newPassword := "second test passphrase"
	panel.PutJSON(accountURL, map[string]string{
		"name": "Alex Updated", "email": "updated@example.com",
		"password": newPassword, "password_confirmation": newPassword, "current_password": "password",
	}).AssertRedirect(adminUsersPath)
	newAdmin.Get(adminUsersPath).AssertRedirect("/admin/login")
	newAdmin.Post("/admin/login", credentials).AssertRedirectBackWithErrors("credentials")
	credentials.Set("password", newPassword)
	newAdmin.Post("/admin/login", credentials).AssertRedirect("/admin")

	panel.Delete(accountURL).AssertRedirect(adminUsersPath).AssertFlash("user_notice", "User deleted.")
	panel.Get(accountURL + "/edit").AssertStatus(http.StatusNotFound)
	newAdmin.Get(adminUsersPath).AssertRedirect("/admin/login")
	client.AssertDatabaseMissing("users", db.Values{"id": userID})
	client.AssertDatabaseHas("users", db.Values{"id": member.ID, "is_admin": false})
}

func TestAdminUserManagementRequiresAnAdministrator(t *testing.T) {
	client := tests.New(t)
	member := client.Create(factories.User)
	admin := client.Create(factories.User, func(user *models.User) { user.IsAdmin = true })
	adminURL := fmt.Sprintf("%s/%d", adminUsersPath, admin.ID)
	client.Get(adminUsersPath).AssertRedirect("/admin/login")
	client.Post(adminUsersPath, nil).AssertRedirect("/admin/login")

	nonAdmin := client.NewBrowser().ActingAs(&member)
	nonAdmin.Get(adminUsersPath).AssertStatus(http.StatusForbidden)
	nonAdmin.Get(adminUsersPath + "/create").AssertStatus(http.StatusForbidden)
	nonAdmin.PostJSON(adminUsersPath, nil).AssertStatus(http.StatusForbidden)
	nonAdmin.Get(adminURL + "/edit").AssertStatus(http.StatusForbidden)
	nonAdmin.PutJSON(adminURL, nil).AssertStatus(http.StatusForbidden)
	nonAdmin.DeleteJSON(adminURL).AssertStatus(http.StatusForbidden)

	panel := inertiaAdmin(t, client.NewBrowser().ActingAs(&admin))
	memberURL := fmt.Sprintf("%s/%d", adminUsersPath, member.ID)
	panel.Get(memberURL + "/edit").AssertStatus(http.StatusNotFound)
	panel.PutJSON(memberURL, nil).AssertStatus(http.StatusNotFound)
	panel.Delete(memberURL).AssertStatus(http.StatusNotFound)
	panel.Get(adminURL+"/edit").AssertProp("can_delete", false)
	panel.Delete(adminURL).AssertStatus(http.StatusForbidden)
	client.AssertDatabaseCount("users", 2)
}

func TestAdminUserManagementValidatesEmailsAndPasswords(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, func(user *models.User) {
		user.Email = "Owner@Example.com"
		user.IsAdmin = true
	})
	client.Create(factories.User, func(user *models.User) { user.Email = "Member@Example.com" })
	panel := inertiaAdmin(t, client.NewBrowser().ActingAs(&admin))
	panel.PostJSON(adminUsersPath, map[string]string{
		"name": "A new admin", "email": "member@example.com", "password": "short", "password_confirmation": "short",
	}).AssertUnprocessable().AssertInvalid("email", "password")
	panel.PostJSON(adminUsersPath, map[string]string{"name": "A new admin", "email": "new@example.com"}).
		AssertUnprocessable().AssertInvalid("password")

	accountURL := fmt.Sprintf("%s/%d", adminUsersPath, admin.ID)
	panel.PutJSON(accountURL, map[string]string{
		"name": "Owner", "email": "member@example.com",
	}).AssertUnprocessable().AssertInvalid("email")
	panel.PutJSON(accountURL, map[string]string{
		"name": "Owner", "email": "owner@example.com",
		"password": "a new test passphrase", "password_confirmation": "a mismatched passphrase",
	}).AssertUnprocessable().AssertInvalid("password")
	panel.PutJSON(accountURL, map[string]string{
		"name": "Owner", "email": "owner@example.com", "password_confirmation": "a new test passphrase",
	}).AssertUnprocessable().AssertInvalid("password")
	panel.PutJSON(accountURL, map[string]string{"name": "Owner", "email": "owner@example.com"}).
		AssertRedirect(adminUsersPath)
	client.AssertDatabaseHas("users", db.Values{"id": admin.ID, "email": "owner@example.com", "password": admin.Password})
	client.AssertDatabaseCount("users", 2)
}

func TestChangingCredentialsRequiresTheCurrentPassword(t *testing.T) {
	client := tests.New(t)
	isAdmin := func(user *models.User) { user.IsAdmin = true }
	admin := client.Create(factories.User, isAdmin)
	other := client.Create(factories.User, isAdmin)
	panel := inertiaAdmin(t, client.NewBrowser().ActingAs(&admin))
	newPassword := "a new test passphrase"

	for _, user := range []models.User{admin, other} {
		accountURL := fmt.Sprintf("%s/%d", adminUsersPath, user.ID)
		for _, currentPassword := range []string{"", "wrong password"} {
			panel.PutJSON(accountURL, map[string]string{
				"name": user.Name, "email": "changed@example.com", "current_password": currentPassword,
			}).AssertUnprocessable().AssertInvalid("current_password")
			panel.PutJSON(accountURL, map[string]string{
				"name": user.Name, "email": user.Email, "current_password": currentPassword,
				"password": newPassword, "password_confirmation": newPassword,
			}).AssertUnprocessable().AssertInvalid("current_password")
		}
		client.AssertDatabaseHas("users", db.Values{"id": user.ID, "email": user.Email, "password": user.Password})
	}

	otherSession := client.NewBrowser().From("/admin/login")
	otherSession.Post("/admin/login", url.Values{"email": {admin.Email}, "password": {"password"}}).AssertRedirect("/admin")
	otherSession.Get(adminUsersPath).AssertOK()

	panel.PutJSON(fmt.Sprintf("%s/%d", adminUsersPath, admin.ID), map[string]string{
		"name": admin.Name, "email": admin.Email, "current_password": "password",
		"password": newPassword, "password_confirmation": newPassword,
	}).AssertRedirect(adminUsersPath)
	panel.Get(adminUsersPath).AssertOK().AssertInertia("Admin/Users/Index")
	otherSession.Get(adminUsersPath).AssertRedirect("/admin/login")
}

func TestCurrentPasswordChecksAreThrottledPerAdministrator(t *testing.T) {
	client := tests.New(t)
	isAdmin := func(user *models.User) { user.IsAdmin = true }
	admin := client.Create(factories.User, isAdmin)
	other := client.Create(factories.User, isAdmin)
	panel := inertiaAdmin(t, client.NewBrowser().ActingAs(&admin))
	guess := func(user models.User, currentPassword string) *webtest.Response {
		return panel.PutJSON(fmt.Sprintf("%s/%d", adminUsersPath, user.ID), map[string]string{
			"name": user.Name, "email": "changed@example.com", "current_password": currentPassword,
		})
	}

	for i := range 5 {
		guess([]models.User{admin, other}[i%2], "wrong password").AssertUnprocessable().AssertInvalid("current_password")
	}
	guess(other, "password").AssertUnprocessable().
		AssertInvalidMessage("current_password", "Too many attempts. Try again in 12 seconds.")
	client.AssertDatabaseHas("users", db.Values{"id": other.ID, "email": other.Email})

	client.Travel(time.Minute)
	guess(other, "password").AssertRedirect(adminUsersPath)
	client.AssertDatabaseHas("users", db.Values{"id": other.ID, "email": "changed@example.com"})
}
