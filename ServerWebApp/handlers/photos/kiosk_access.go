package photos

import (
	"context"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type kioskIDKey struct{}

func AuthenticateKiosk(r *web.Request, next web.Next) *web.Response {
	token := r.BearerToken()
	if token == "" {
		return unauthorized()
	}

	ctx := db.ReadFromWriter(r)
	kiosk, err := model.Query[models.Kiosk]().WhereEq("token_hash", models.KioskTokenHash(token)).First(ctx)
	if db.IsNotFound(err) {
		return unauthorized()
	}
	if err != nil {
		return web.Fail(err)
	}

	return next(r.WithContext(context.WithValue(ctx, kioskIDKey{}, kiosk.ID)))
}

func activeEventID(ctx context.Context, kioskID int64) (int64, error) {
	now := date.Now(ctx).UTC()
	rows, err := db.Select[struct{ EventID int64 }](ctx, `
		select a.event_id
		from kiosk_assignments a
		join events e on e.id = a.event_id
		where a.kiosk_id = ? and a.detached_at is null and a.expires_at > ?
		and e.deleted_at is null and e.starts_at <= ? and e.ends_at > ?
	`, kioskID, now, now, now)
	if err != nil {
		return 0, err
	}
	if len(rows) == 0 {
		return 0, nil
	}
	return rows[0].EventID, nil
}

func unauthorized() *web.Response {
	return web.Abortf(http.StatusUnauthorized, "A valid kiosk token is required.").
		WithHeader("WWW-Authenticate", "Bearer")
}
