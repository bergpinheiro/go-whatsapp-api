package middleware

import (
	"strings"

	"github.com/aldinokemal/go-whatsapp-web-multidevice/config"
	domainAuth "github.com/aldinokemal/go-whatsapp-web-multidevice/domains/auth"
	"github.com/aldinokemal/go-whatsapp-web-multidevice/pkg/utils"
	"github.com/gofiber/fiber/v2"
)

func extractAPIKey(c *fiber.Ctx) string {
	if key := strings.TrimSpace(c.Get(domainAuth.APIKeyHeader)); key != "" {
		return key
	}
	// Browser WebSocket API cannot set custom headers; allow query param for /ws upgrades.
	if key := strings.TrimSpace(c.Query("api_key")); key != "" {
		return key
	}
	return ""
}

func ApiKeyAuth(authService domainAuth.IAuthUsecase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if !config.AppRequireAuth || isPublicPath(c.Path()) {
			return c.Next()
		}

		apiKey := extractAPIKey(c)
		if apiKey == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(utils.ResponseData{
				Status:  fiber.StatusUnauthorized,
				Code:    "API_KEY_REQUIRED",
				Message: "missing X-API-Key header",
			})
		}

		authCtx, err := authService.ValidateAPIKey(c.UserContext(), apiKey)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(utils.ResponseData{
				Status:  fiber.StatusUnauthorized,
				Code:    "AUTHENTICATION_ERROR",
				Message: err.Error(),
			})
		}

		c.SetUserContext(domainAuth.WithAuthContext(c.UserContext(), authCtx))
		if strings.TrimSpace(c.Get(domainAuth.APIKeyHeader)) == "" {
			c.Request().Header.Set(domainAuth.APIKeyHeader, apiKey)
		}
		return c.Next()
	}
}

func isPublicPath(path string) bool {
	path = strings.TrimSpace(path)
	if path == "" || path == "/" {
		return true
	}
	if path == "/health" {
		return true
	}
	if strings.HasPrefix(path, "/media/s/") {
		return true
	}

	base := strings.TrimRight(config.AppBasePath, "/")
	if base != "" {
		if path == base || path == base+"/" {
			return true
		}
		if strings.HasPrefix(path, base+"/statics/") ||
			strings.HasPrefix(path, base+"/components/") ||
			strings.HasPrefix(path, base+"/assets/") ||
			strings.HasPrefix(path, base+"/layout/") ||
			strings.HasPrefix(path, base+"/pages/") ||
			strings.HasPrefix(path, base+"/docs") ||
			path == base+"/app.js" ||
			path == base+"/router.js" {
			return true
		}
		if path == base+"/chatwoot/webhook" || strings.HasPrefix(path, base+"/chatwoot/webhook/") {
			return true
		}
		if strings.HasPrefix(path, base+"/media/s/") {
			return true
		}
		return false
	}

	if strings.HasPrefix(path, "/statics/") ||
		strings.HasPrefix(path, "/components/") ||
		strings.HasPrefix(path, "/assets/") ||
		strings.HasPrefix(path, "/layout/") ||
		strings.HasPrefix(path, "/pages/") ||
		strings.HasPrefix(path, "/docs") ||
		path == "/app.js" ||
		path == "/router.js" {
		return true
	}
	if path == "/chatwoot/webhook" || strings.HasPrefix(path, "/chatwoot/webhook/") {
		return true
	}

	return false
}
