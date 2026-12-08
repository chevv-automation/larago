package repositories

import (
	"go.laravel.com/model"

	"app/models"
)

type ItemRepository interface {
	Repository[models.Item, int64]
}

type items struct {
	CRUD[models.Item, int64]
}

func NewItems() ItemRepository {
	return items{CRUD[models.Item, int64]{
		Sorts:       []string{"id", "name", "sku", "price", "stock", "active", "created_at", "updated_at"},
		SoftDeletes: true,
		Filters: map[string]Filter[models.Item]{
			"search": searchItems,
		},
	}}
}

func searchItems(q *model.Builder[models.Item], value string) *model.Builder[models.Item] {
	return q.WhereGroup(func(q *model.Builder[models.Item]) *model.Builder[models.Item] {
		return q.WhereLike("name", "%"+value+"%", false).OrWhereLike("sku", "%"+value+"%", false)
	})
}
