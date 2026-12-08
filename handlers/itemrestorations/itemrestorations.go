package itemrestorations

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/services"
)

func Store(r *web.Request) *web.Response {
	if err := services.From(r).Items.Restore(r, r.PathValue("item")); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Item restored.")

	return web.RedirectRoute("items.index")
}
