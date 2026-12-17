package photos

import (
	"app/actions"

	"go.laravel.com/web"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StorePhoto]()
	if err != nil {
		return web.Fail(err)
	}

	inputPhoto := actions.StorePhotoInput{
		Photo:         form.Photo,
		KioskID:       1, // for now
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
