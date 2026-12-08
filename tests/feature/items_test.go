package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestItemsNeedTheirPermissions(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Get("/items").AssertRedirect("/login")
	client.ActingAs(&user).Get("/items").AssertForbidden()
	client.ActingAs(&user).Post("/items", url.Values{}).AssertForbidden()
}

func TestItemsNeedTheirRequiredFields(t *testing.T) {
	client := tests.New(t)
	manager := itemManager(t, client)

	client.ActingAs(&manager).From("/items/create").
		Post("/items", url.Values{}).
		AssertRedirectBackWithErrors("name")
}

func TestItemsCanBeCreatedUpdatedAndDeleted(t *testing.T) {
	client := tests.New(t)
	manager := itemManager(t, client)
	input := url.Values{
		"name":   {"Sample name"},
		"sku":    {"Sample sku"},
		"price":  {"42"},
		"stock":  {"42"},
		"active": {"1"},
	}

	client.ActingAs(&manager).Get("/items").AssertOK().AssertInertia("items/Index")
	client.ActingAs(&manager).Post("/items", input).AssertRedirect("/items")
	client.AssertDatabaseHas("items", db.Values{
		"name":   "Sample name",
		"sku":    "Sample sku",
		"price":  42,
		"stock":  42,
		"active": true,
	})

	item, err := model.Query[models.Item]().Latest("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/items/%d", item.ID)

	client.ActingAs(&manager).Get(path + "/edit").AssertOK().AssertInertia("items/Form")
	client.ActingAs(&manager).Put(path, input).AssertRedirect("/items")
	client.ActingAs(&manager).Delete(path).AssertRedirect("/items")
	client.AssertDatabaseHas("activity_log", db.Values{
		"event":        "deleted",
		"subject_type": model.MorphName[models.Item](),
		"subject_id":   subjectKey(item.ID),
	})

	client.ActingAs(&manager).Post(path+"/restore", nil).AssertRedirect("/items")
	restored, err := model.Find[models.Item](client.Context(), item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if restored.DeletedAt != nil {
		t.Fatal("the item was not restored")
	}
}

func TestItemsCanBeDeletedInBulk(t *testing.T) {
	client := tests.New(t)
	manager := itemManager(t, client)
	items := client.CreateMany(2, factories.Item)

	client.ActingAs(&manager).
		Post("/items/bulk-delete", url.Values{"ids[]": {fmt.Sprint(items[0].ID), fmt.Sprint(items[1].ID)}}).
		AssertRedirect("/items")

	client.ActingAs(&manager).Get("/items").AssertProp("items.items", []any{})
}

func TestItemsCanBeExported(t *testing.T) {
	client := tests.New(t)
	manager := itemManager(t, client)
	item := client.Create(factories.Item)

	client.ActingAs(&manager).Get("/items/export").
		AssertOK().
		AssertHeaderContains("Content-Disposition", "items.csv").
		AssertSee(fmt.Sprintf("\n%d,", item.ID))
}

func itemManager(t *testing.T, client *laraveltest.Client) models.User {
	t.Helper()

	user := client.Create(factories.User)
	assignRole(t, client, &user, "item-manager", "item.view", "item.create", "item.update", "item.delete")

	return user
}
