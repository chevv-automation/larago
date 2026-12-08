package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Item = factory.New(func(fake *factory.Faker) models.Item {
	return models.Item{
		Name:   fake.Words(3),
		Sku:    fake.Words(3),
		Price:  int64(fake.Number(1, 1000)),
		Stock:  int64(fake.Number(1, 1000)),
		Active: fake.Boolean(50),
	}
})
