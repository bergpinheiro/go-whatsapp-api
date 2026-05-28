package rest

import (
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestInitRestDocs(t *testing.T) {
	app := fiber.New()
	spec := []byte("openapi: 3.0.0\ninfo:\n  title: Test\n  version: 1.0.0\npaths: {}\n")
	InitRestDocs(app, spec, "")

	t.Run("openapi yaml", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/docs/openapi.yaml", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("app.Test() error = %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != fiber.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}
		if ct := resp.Header.Get("Content-Type"); ct != "application/yaml; charset=utf-8" {
			t.Fatalf("content-type = %q", ct)
		}
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatalf("ReadAll() error = %v", err)
		}
		if string(body) != string(spec) {
			t.Fatalf("body mismatch")
		}
	})

	t.Run("swagger ui", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/docs", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("app.Test() error = %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != fiber.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatalf("ReadAll() error = %v", err)
		}
		if len(body) == 0 || !strings.Contains(string(body), "swagger-ui") {
			t.Fatalf("expected swagger UI html")
		}
		if !strings.Contains(string(body), "/docs/openapi.yaml") {
			t.Fatalf("expected absolute openapi spec url")
		}
	})
}
