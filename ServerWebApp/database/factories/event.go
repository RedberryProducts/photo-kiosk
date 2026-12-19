package factories

import (
	"time"

	"app/models"

	"go.laravel.com/factory"
)

var Event = factory.New(func(fake *factory.Faker) models.Event {
	return models.Event{
		Name:     fake.Unique().Name(),
		Slug:     fake.Unique().Slug(),
		StartsAt: fake.Now(),
		EndsAt:   fake.Future(24 * time.Hour),
	}
})
