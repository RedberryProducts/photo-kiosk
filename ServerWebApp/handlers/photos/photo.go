package photos

import (
	"net/http"

	"app/actions"
	"app/handlers/kiosk"

	"go.laravel.com/web"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StorePhoto]()
	if err != nil {
		return web.Fail(err)
	}

	device := kiosk.Current(r)
	if device.EventID == nil || *device.EventID != form.EventID {
		return web.Abortf(http.StatusForbidden, "This kiosk is not assigned to event %d.", form.EventID)
	}

	inputPhoto := actions.StorePhotoInput{
		Photo:         form.Photo,
		KioskID:       device.ID,
		EventID:       form.EventID,
		ClientPhotoID: form.ClientPhotoID,
		CapturedAt:    form.CapturedAt,
	}

	photo, err := actions.StorePhoto(r, inputPhoto)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": photo})
}
