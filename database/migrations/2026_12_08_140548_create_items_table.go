package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createItemsTable(ctx context.Context) error {
	return schema.Create(ctx, "items", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("sku")
		table.BigInteger("price")
		table.BigInteger("stock")
		table.Boolean("active").Default(false)
		table.Timestamps()
		table.SoftDeletes()
	})
}
