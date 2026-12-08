package items

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/repositories"
	"app/services"
)

type ItemForm struct {
	Name   string `json:"name"`
	Sku    string `json:"sku"`
	Price  int64  `json:"price"`
	Stock  int64  `json:"stock"`
	Active bool   `json:"active"`
}

func (f *ItemForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Sku, rule.Required, rule.Max(255)),
		rule.Field(&f.Price, rule.Required),
		rule.Field(&f.Stock, rule.Required),
	)
}

func Index(r *web.Request) *web.Response {
	query, err := r.Query[repositories.ListQuery]()
	if err != nil {
		return web.Fail(err)
	}

	items, err := services.From(r).Items.List(r, query)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("items/Index", inertia.Props{"items": items, "query": query})
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("items/Form")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ItemForm]()
	if err != nil {
		return web.Fail(err)
	}

	item := models.Item{
		Name:   form.Name,
		Sku:    form.Sku,
		Price:  form.Price,
		Stock:  form.Stock,
		Active: form.Active,
	}
	if err := services.From(r).Items.Create(r, &item); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Item created.")

	return web.RedirectRoute("items.index")
}

func Edit(r *web.Request) *web.Response {
	item, err := services.From(r).Items.Find(r, r.PathValue("item"))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("items/Form", inertia.Props{"item": item})
}

func Update(r *web.Request) *web.Response {
	items := services.From(r).Items

	item, err := items.Find(r, r.PathValue("item"))
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ItemForm]()
	if err != nil {
		return web.Fail(err)
	}

	values := db.Values{
		"name":   form.Name,
		"sku":    form.Sku,
		"price":  form.Price,
		"stock":  form.Stock,
		"active": form.Active,
	}
	if err := items.Update(r, &item, values); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Item updated.")

	return web.RedirectRoute("items.index")
}

func Destroy(r *web.Request) *web.Response {
	if err := services.From(r).Items.Delete(r, r.PathValue("item")); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Item deleted.")

	return web.RedirectRoute("items.index")
}
