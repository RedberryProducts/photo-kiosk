package factories

import (
	"uuid"

	"app/models"

	"go.laravel.com/factory"
)

var Photo = factory.New(func(fake *factory.Faker) models.Photo {
	return models.Photo{
		KioskID:       1,
		ClientPhotoID: new(uuid.NewV4()),
		StoragePath:   "photos/" + fake.UUID() + ".jpg",
		ShareToken:    fake.UUID(),
		MimeType:      "image/jpeg",
		SizeBytes:     2048000,
		CapturedAt:    fake.Now(),
	}
}).For("event", Event)
