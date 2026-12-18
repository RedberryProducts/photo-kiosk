package feature_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/database/migrations"
	"app/models"
	"app/tests"
)

func TestAdminCreationRejectsCaseInsensitiveDuplicateEmails(t *testing.T) {
	for _, isAdmin := range []bool{false, true} {
		for _, email := range []string{"admin@example.com", "ADMIN@example.com"} {
			t.Run(fmt.Sprintf("existing admin=%t input=%s", isAdmin, email), func(t *testing.T) {
				client := tests.New(t)
				client.Create(factories.User, func(user *models.User) {
					user.Email = "Admin@example.com"
					user.IsAdmin = isAdmin
				})

				client.Command("admin:create",
					laraveltest.Answer("Admin name", "PhotoKiosk Admin"),
					laraveltest.Answer("Admin email address", email),
					laraveltest.Answer("Admin password (at least 15 characters)", "an admin test passphrase"),
					laraveltest.Answer("Confirm admin password", "an admin test passphrase"),
				).AssertFailed().AssertErrorOutputContains("The email has already been taken.")

				client.AssertDatabaseCount("users", 1)
				client.AssertDatabaseHas("users", db.Values{"email": "Admin@example.com", "is_admin": isAdmin})
			})
		}
	}
}

func TestUserEmailsAreCaseInsensitivelyUniqueInDatabase(t *testing.T) {
	for _, operation := range []string{"insert", "update"} {
		t.Run(operation, func(t *testing.T) {
			client := tests.New(t)
			client.Create(factories.User, func(user *models.User) {
				user.Email = "Admin@example.com"
			})
			other := client.Create(factories.User, func(user *models.User) {
				user.Email = "other@example.com"
			})

			err := db.Transaction(client.Context(), func(ctx context.Context) error {
				if operation == "insert" {
					_, err := db.Exec(ctx, `insert into users (name, email, password, created_at, updated_at)
						values ('Duplicate', 'admin@example.com', 'unused', now(), now())`)
					return err
				}

				_, err := db.Exec(ctx, "update users set email = ? where id = ?", "ADMIN@example.com", other.ID)
				return err
			})
			if !db.IsUniqueViolation(err) {
				t.Fatalf("expected a case-insensitive unique violation, got %v", err)
			}
			client.AssertDatabaseCount("users", 2)
			client.AssertDatabaseHas("users", db.Values{"id": other.ID, "email": "other@example.com"})
		})
	}
}

func TestUserEmailUniquenessMigrationStopsForExistingCollisions(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	if _, err := db.Exec(ctx, "drop index users_email_lower_unique"); err != nil {
		t.Fatal(err)
	}
	first := client.Create(factories.User, func(user *models.User) {
		user.Email = "Admin@example.com"
	})
	second := client.Create(factories.User, func(user *models.User) {
		user.Email = "admin@example.com"
	})

	var migration db.Migration
	for _, candidate := range migrations.All {
		if candidate.Name == "2026_12_17_000001_make_user_emails_case_insensitively_unique" {
			migration = candidate
			break
		}
	}
	if migration.Run == nil {
		t.Fatal("case-insensitive email uniqueness migration is not registered")
	}

	err := db.Transaction(ctx, migration.Run)
	if err == nil || !strings.Contains(err.Error(), "resolve duplicate accounts and rerun migrations") ||
		!strings.Contains(err.Error(), "admin@example.com") ||
		!strings.Contains(err.Error(), fmt.Sprintf("user IDs %d, %d", first.ID, second.ID)) {
		t.Fatalf("expected an actionable collision error with both user IDs, got %v", err)
	}
	client.AssertDatabaseCount("users", 2)
	client.AssertDatabaseHas("users", db.Values{"id": first.ID, "email": "Admin@example.com"})
	client.AssertDatabaseHas("users", db.Values{"id": second.ID, "email": "admin@example.com"})

	if err := model.Delete(ctx, &second); err != nil {
		t.Fatal(err)
	}
	if err := db.Transaction(ctx, migration.Run); err != nil {
		t.Fatalf("migration should succeed after resolving collisions: %v", err)
	}
	client.AssertDatabaseHas("users", db.Values{"id": first.ID, "email": "Admin@example.com"})

	err = db.Transaction(ctx, func(ctx context.Context) error {
		_, err := db.Exec(ctx, `insert into users (name, email, password, created_at, updated_at)
			values ('Duplicate', 'admin@example.com', 'unused', now(), now())`)
		return err
	})
	if !db.IsUniqueViolation(err) {
		t.Fatalf("expected the migration to enforce case-insensitive uniqueness, got %v", err)
	}
}
