package rest

import (
	domainDevice "github.com/aldinokemal/go-whatsapp-web-multidevice/domains/device"
	"github.com/aldinokemal/go-whatsapp-web-multidevice/pkg/utils"
	"github.com/gofiber/fiber/v2"
)

type DeviceSettings struct {
	Service domainDevice.IDeviceSettingsUsecase
}

func InitRestDeviceSettings(app fiber.Router, svc domainDevice.IDeviceSettingsUsecase) DeviceSettings {
	handler := DeviceSettings{Service: svc}

	app.Get("/me/devices/:device_id/settings", handler.GetMyDeviceSettings)
	app.Patch("/me/devices/:device_id/settings", handler.PatchMyDeviceSettings)
	app.Get("/admin/devices/:device_id/settings", handler.GetAdminDeviceSettings)
	app.Patch("/admin/devices/:device_id/settings", handler.PatchAdminDeviceSettings)

	return handler
}

func (h *DeviceSettings) GetMyDeviceSettings(c *fiber.Ctx) error {
	settings, err := h.Service.GetSettings(c.UserContext(), c.Params("device_id"))
	if err != nil {
		return mapAuthError(c, err)
	}
	return c.JSON(utils.ResponseData{
		Status:  200,
		Code:    "SUCCESS",
		Message: "Device settings retrieved",
		Results: settings,
	})
}

func (h *DeviceSettings) PatchMyDeviceSettings(c *fiber.Ctx) error {
	var patch domainDevice.PatchDeviceSettingsRequest
	if err := c.BodyParser(&patch); err != nil {
		return utils.ResponseError(c, "invalid request body")
	}
	settings, err := h.Service.PatchSettings(c.UserContext(), c.Params("device_id"), patch)
	if err != nil {
		return mapAuthError(c, err)
	}
	return c.JSON(utils.ResponseData{
		Status:  200,
		Code:    "SUCCESS",
		Message: "Device settings updated",
		Results: settings,
	})
}

func (h *DeviceSettings) GetAdminDeviceSettings(c *fiber.Ctx) error {
	return h.GetMyDeviceSettings(c)
}

func (h *DeviceSettings) PatchAdminDeviceSettings(c *fiber.Ctx) error {
	return h.PatchMyDeviceSettings(c)
}
