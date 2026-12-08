package itemexports

import (
	"go.laravel.com/web"

	"app/models"
	"app/repositories"
	"app/services"
	"app/support/csvexport"
)

var columns = []csvexport.Column[models.Item]{
	{Header: "ID", Value: func(m models.Item) string { return csvexport.Int(m.ID) }},
	{Header: "Name", Value: func(m models.Item) string { return m.Name }},
	{Header: "Sku", Value: func(m models.Item) string { return m.Sku }},
	{Header: "Price", Value: func(m models.Item) string { return csvexport.Int(m.Price) }},
	{Header: "Stock", Value: func(m models.Item) string { return csvexport.Int(m.Stock) }},
	{Header: "Active", Value: func(m models.Item) string { return csvexport.Bool(m.Active) }},
	{Header: "Created at", Value: func(m models.Item) string { return csvexport.Time(m.CreatedAt) }},
	{Header: "Deleted at", Value: func(m models.Item) string { return csvexport.OptionalTime(m.DeletedAt) }},
}

// Show downloads the items the list's filters and sort select, as a CSV.
func Show(r *web.Request) *web.Response {
	query, err := r.Query[repositories.ListQuery]()
	if err != nil {
		return web.Fail(err)
	}

	rows, err := services.From(r).Items.Rows(r, query)
	if err != nil {
		return web.Fail(err)
	}

	return csvexport.Download("items.csv", columns, rows)
}
