package factories

import (
	"app/models"

	"go.laravel.com/factory"
)

var Event = factory.New(func(fake *factory.Faker) models.Event {
	return models.Event{
		Name: fake.Sentence(),
		Slug: fake.Unique().Slug(),
	}
})
