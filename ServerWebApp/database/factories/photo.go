package factories

import (
	"app/models"
	"uuid"

	"go.laravel.com/factory"
)

var Photo = factory.New(func(fake *factory.Faker) models.Photo {
	return models.Photo{
		EventID:       1,
		KioskID:       1,
		ClientPhotoID: uuid.NewV4(),
		StoragePath:   "photos/" + fake.UUID() + ".jpg",
		ShareToken:    fake.UUID(),
		MimeType:      "image/jpeg",
		SizeBytes:     2048000,
		CapturedAt:    fake.Now(),
	}
})
