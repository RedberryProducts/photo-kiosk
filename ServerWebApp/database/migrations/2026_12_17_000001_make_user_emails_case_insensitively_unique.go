package migrations

import (
	"context"
	"fmt"

	"go.laravel.com/db"
)

func makeUserEmailsCaseInsensitivelyUnique(ctx context.Context) error {
	if _, err := db.Exec(ctx, "lock table users in share mode"); err != nil {
		return err
	}

	collisions, err := db.Select[struct {
		Email string
		IDs   string `db:"ids"`
	}](ctx, `
		select lower(email) as email, string_agg(id::text, ', ' order by id) as ids
		from users
		group by lower(email)
		having count(*) > 1
		order by lower(email)
		limit 1
	`)
	if err != nil {
		return err
	}
	if len(collisions) > 0 {
		return fmt.Errorf("cannot enforce case-insensitive email uniqueness: %q is shared by user IDs %s; resolve duplicate accounts and rerun migrations", collisions[0].Email, collisions[0].IDs)
	}

	_, err = db.Exec(ctx, "create unique index users_email_lower_unique on users (lower(email))")
	return err
}
