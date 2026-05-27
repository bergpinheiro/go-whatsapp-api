package middleware

import (
	"strings"

	domainAuth "github.com/aldinokemal/go-whatsapp-web-multidevice/domains/auth"
	"github.com/aldinokemal/go-whatsapp-web-multidevice/pkg/utils"
	"github.com/gofiber/fiber/v2"
)

func AuthzDevice(authService domainAuth.IAuthUsecase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authCtx := domainAuth.MustFromContext(c.UserContext())
		if authCtx == nil {
			return c.Next()
		}

		deviceID := strings.TrimSpace(c.Get(DeviceIDHeader))
		if deviceID == "" {
			deviceID = strings.TrimSpace(c.Query("device_id"))
		}
		if deviceID == "" {
			deviceID = strings.TrimSpace(c.Params("device_id"))
		}

		if authCtx.IsSession() && deviceID == "" && authCtx.DeviceID != nil {
			deviceID = *authCtx.DeviceID
			c.Request().Header.Set(DeviceIDHeader, deviceID)
		}

		if deviceID == "" {
			return c.Next()
		}

		if err := authService.CanAccessDevice(c.UserContext(), deviceID); err != nil {
			return c.Status(fiber.StatusForbidden).JSON(utils.ResponseData{
				Status:  fiber.StatusForbidden,
				Code:    "FORBIDDEN",
				Message: err.Error(),
			})
		}

		return c.Next()
	}
}
