package rest

import (
	"time"

	domainAuth "github.com/aldinokemal/go-whatsapp-web-multidevice/domains/auth"
	"github.com/aldinokemal/go-whatsapp-web-multidevice/pkg/utils"
	"github.com/gofiber/fiber/v2"
)

type Me struct {
	Auth domainAuth.IAuthUsecase
}

func InitRestMe(app fiber.Router, auth domainAuth.IAuthUsecase) Me {
	handler := Me{Auth: auth}

	app.Get("/me", handler.GetProfile)
	app.Get("/me/keys", handler.ListKeys)
	app.Post("/me/devices/:device_id/keys", handler.CreateSessionKey)
	app.Delete("/me/keys/:key_id", handler.RevokeKey)

	return handler
}

func (h *Me) GetProfile(c *fiber.Ctx) error {
	authCtx := domainAuth.MustFromContext(c.UserContext())
	if authCtx == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(utils.ResponseData{
			Status:  fiber.StatusUnauthorized,
			Code:    "AUTHENTICATION_ERROR",
			Message: "authentication required",
		})
	}

	results := map[string]any{
		"key_id":   authCtx.KeyID,
		"key_type": authCtx.KeyType,
	}
	if authCtx.AccountID != nil {
		results["account_id"] = *authCtx.AccountID
		account, err := h.Auth.GetAccount(c.UserContext(), *authCtx.AccountID)
		if err == nil && account != nil {
			results["account"] = account
		}
	}
	if authCtx.DeviceID != nil {
		results["device_id"] = *authCtx.DeviceID
	}

	return c.JSON(utils.ResponseData{
		Status:  200,
		Code:    "SUCCESS",
		Message: "Profile retrieved",
		Results: results,
	})
}

func (h *Me) ListKeys(c *fiber.Ctx) error {
	keys, err := h.Auth.ListAccessibleKeys(c.UserContext())
	if err != nil {
		return mapAuthError(c, err)
	}

	safeKeys := make([]map[string]any, 0, len(keys))
	for _, key := range keys {
		safeKeys = append(safeKeys, map[string]any{
			"id":         key.ID,
			"key_type":   key.KeyType,
			"key_prefix": key.KeyPrefix,
			"name":       key.Name,
			"account_id": key.AccountID,
			"device_id":  key.DeviceID,
			"expires_at": key.ExpiresAt,
			"last_used_at": key.LastUsedAt,
			"created_at": key.CreatedAt,
		})
	}

	return c.JSON(utils.ResponseData{
		Status:  200,
		Code:    "SUCCESS",
		Message: "Keys listed",
		Results: safeKeys,
	})
}

func (h *Me) CreateSessionKey(c *fiber.Ctx) error {
	var req struct {
		Name      string `json:"name"`
		ExpiresAt string `json:"expires_at"`
	}
	if err := c.BodyParser(&req); err != nil {
		req.Name = ""
	}

	var expiresAt *time.Time
	if req.ExpiresAt != "" {
		parsed, err := time.Parse(time.RFC3339, req.ExpiresAt)
		if err != nil {
			return utils.ResponseError(c, "invalid expires_at format, use RFC3339")
		}
		expiresAt = &parsed
	}

	result, err := h.Auth.CreateSessionKey(c.UserContext(), c.Params("device_id"), req.Name, expiresAt)
	if err != nil {
		return mapAuthError(c, err)
	}

	return c.JSON(utils.ResponseData{
		Status:  200,
		Code:    "SUCCESS",
		Message: "Session API key created",
		Results: map[string]any{
			"key": map[string]any{
				"id":         result.Key.ID,
				"key_type":   result.Key.KeyType,
				"key_prefix": result.Key.KeyPrefix,
				"name":       result.Key.Name,
				"account_id": result.Key.AccountID,
				"device_id":  result.Key.DeviceID,
				"expires_at": result.Key.ExpiresAt,
				"created_at": result.Key.CreatedAt,
			},
			"api_key": result.PlainKey,
		},
	})
}

func (h *Me) RevokeKey(c *fiber.Ctx) error {
	if err := h.Auth.RevokeKey(c.UserContext(), c.Params("key_id")); err != nil {
		return mapAuthError(c, err)
	}

	return c.JSON(utils.ResponseData{
		Status:  200,
		Code:    "SUCCESS",
		Message: "API key revoked",
	})
}
