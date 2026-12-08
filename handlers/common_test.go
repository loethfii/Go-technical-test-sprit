package handlers_test

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"user-management-go/handlers"
)

func TestStrictJSONBodies(t *testing.T) {
	app := fiber.New(fiber.Config{ErrorHandler: handlers.ErrorHandler})
	app.Post("/", func(c *fiber.Ctx) error {
		var input struct {
			Name string `json:"name"`
		}
		if err := handlers.Decode(c, &input); err != nil {
			return err
		}
		return c.SendStatus(204)
	})
	for _, body := range []string{`{ }`, `null`, `[]`, `"text"`, `{"unknown":1}`, `{"name":"A"}{"name":"B"}`, `{"name":`} {
		req := httptest.NewRequest("POST", "/", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		response, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		if response.StatusCode != 400 {
			t.Errorf("body %s: expected 400 got %d", body, response.StatusCode)
		}
	}
}
