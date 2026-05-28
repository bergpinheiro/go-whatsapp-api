package rest

import (
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v2"
)

func InitRestDocs(app fiber.Router, openAPISpec []byte, basePath string) {
	if len(openAPISpec) == 0 {
		return
	}

	spec := openAPISpec
	specURL := strings.TrimRight(basePath, "/") + "/docs/openapi.yaml"
	if specURL == "/docs/openapi.yaml" {
		specURL = "/docs/openapi.yaml"
	}

	app.Get("/docs/openapi.yaml", func(c *fiber.Ctx) error {
		c.Set("Content-Type", "application/yaml; charset=utf-8")
		c.Set("Cache-Control", "no-cache")
		return c.Send(spec)
	})

	app.Get("/docs", func(c *fiber.Ctx) error {
		c.Set("Content-Type", "text/html; charset=utf-8")
		c.Set("Cache-Control", "no-cache")
		return c.SendString(buildSwaggerUIHTML(specURL))
	})
}

func buildSwaggerUIHTML(specURL string) string {
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>WhatsApp API Documentation</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5.11.0/swagger-ui.css">
  <style>
    html { box-sizing: border-box; overflow-y: scroll; }
    *, *:before, *:after { box-sizing: inherit; }
    body { margin: 0; background: #fafafa; }
  </style>
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@5.11.0/swagger-ui-bundle.js" crossorigin></script>
  <script src="https://unpkg.com/swagger-ui-dist@5.11.0/swagger-ui-standalone-preset.js" crossorigin></script>
  <script>
    window.onload = function () {
      window.ui = SwaggerUIBundle({
        url: %q,
        dom_id: "#swagger-ui",
        deepLinking: true,
        presets: [
          SwaggerUIBundle.presets.apis,
          SwaggerUIStandalonePreset
        ],
        layout: "StandaloneLayout",
        persistAuthorization: true,
        onComplete: function () {
          const storedKey = localStorage.getItem("gowa_api_key") || "";
          if (storedKey && window.ui && window.ui.preauthorizeApiKey) {
            window.ui.preauthorizeApiKey("apiKeyAuth", storedKey);
          }
        }
      });
    };
  </script>
</body>
</html>`, specURL)
}
