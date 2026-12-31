package tests

import (
	"net/http"
	"testing"

	"github.com/gofiber/fiber/v3"
)

// What a handler keeps from a request, for example for work in the background, must still be
// the same after the next request.
func TestIdsOutliveTheirRequest(t *testing.T) {
	app := fiber.New(SetupTest(t).Config())
	var kept []string
	app.Get("/:id", func(c fiber.Ctx) error {
		kept = append(kept, c.Params("id"))
		return nil
	})
	want := []string{"first-id", "other-id", "third-id"}
	for _, id := range want {
		doRequest(t, app, http.MethodGet, "http://localhost/"+id)
	}
	for i, id := range want {
		if kept[i] != id {
			t.Errorf("%q turned into %q", id, kept[i])
		}
	}
}
