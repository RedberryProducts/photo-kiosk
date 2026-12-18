package photos

import (
	"net/http"

	"go.laravel.com/web"

	"app/actions"
)

func Store(r *web.Request) *web.Response {
	kioskID, ok := r.Value(kioskIDKey{}).(int64)
	if !ok {
		return unauthorized()
	}

	eventID, err := activeEventID(r, kioskID)
	if err != nil {
		return web.Fail(err)
	}
	if eventID == 0 {
		return web.Abortf(http.StatusForbidden, "This kiosk has no active event assignment.")
	}

	form, err := r.Validate[StorePhoto]()
	if err != nil {
		return web.Fail(err)
	}
	if form.EventID != eventID {
		return web.Abortf(http.StatusForbidden, "This kiosk is not assigned to the requested event.")
	}

	photo, err := actions.StorePhoto(r, actions.StorePhotoInput{
		Photo:         form.Photo,
		KioskID:       kioskID,
		EventID:       eventID,
		ClientPhotoID: form.ClientPhotoID,
		CapturedAt:    form.CapturedAt,
	})
	if err != nil {
		return web.Fail(err)
	}
	if photo.EventID != eventID {
		return web.Abortf(http.StatusConflict, "This photo ID was already used for a different event.")
	}

	return web.JSON(map[string]any{"data": photo})
}
