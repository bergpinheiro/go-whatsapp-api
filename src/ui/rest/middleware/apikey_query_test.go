package middleware

import (
	"net/http/httptest"
	"testing"

	domainAuth "github.com/aldinokemal/go-whatsapp-web-multidevice/domains/auth"
	"github.com/gofiber/fiber/v2"
)

func TestExtractAPIKeyPrefersHeader(t *testing.T) {
	app := fiber.New()
	app.Get("/probe", func(c *fiber.Ctx) error {
		return c.SendString(extractAPIKey(c))
	})

	req := httptest.NewRequest("GET", "/probe?api_key=from-query", nil)
	req.Header.Set(domainAuth.APIKeyHeader, "from-header")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	buf := make([]byte, 32)
	n, _ := resp.Body.Read(buf)
	if got := string(buf[:n]); got != "from-header" {
		t.Fatalf("extractAPIKey() = %q, want from-header", got)
	}
}

func TestExtractAPIKeyFromQuery(t *testing.T) {
	app := fiber.New()
	app.Get("/probe", func(c *fiber.Ctx) error {
		return c.SendString(extractAPIKey(c))
	})

	req := httptest.NewRequest("GET", "/probe?api_key=from-query", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	buf := make([]byte, 32)
	n, _ := resp.Body.Read(buf)
	if got := string(buf[:n]); got != "from-query" {
		t.Fatalf("extractAPIKey() = %q, want from-query", got)
	}
}
