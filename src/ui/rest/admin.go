package rest

import (
	"time"

	domainAccount "github.com/aldinokemal/go-whatsapp-web-multidevice/domains/account"
	domainAuth "github.com/aldinokemal/go-whatsapp-web-multidevice/domains/auth"
	domainChatStorage "github.com/aldinokemal/go-whatsapp-web-multidevice/domains/chatstorage"
	"github.com/aldinokemal/go-whatsapp-web-multidevice/pkg/utils"
	"github.com/gofiber/fiber/v2"
)

type Admin struct {
	Auth          domainAuth.IAuthUsecase
	ChatRetention domainChatStorage.IChatRetentionUsecase
}

func InitRestAdmin(app fiber.Router, auth domainAuth.IAuthUsecase, chatRetention domainChatStorage.IChatRetentionUsecase) Admin {
	handler := Admin{Auth: auth, ChatRetention: chatRetention}

	app.Post("/admin/accounts", handler.CreateAccount)
	app.Get("/admin/accounts", handler.ListAccounts)
	app.Get("/admin/accounts/:account_id", handler.GetAccount)
	app.Patch("/admin/accounts/:account_id", handler.UpdateAccount)
	app.Post("/admin/accounts/:account_id/keys", handler.CreateAccountKey)
	app.Delete("/admin/keys/:key_id", handler.RevokeKey)
	app.Post("/admin/chat-storage/purge", handler.PurgeChatStorage)

	return handler
}

func (h *Admin) PurgeChatStorage(c *fiber.Ctx) error {
	if h.ChatRetention == nil {
		return utils.ResponseError(c, "chat storage is not configured")
	}

	var req domainChatStorage.PurgeChatStorageRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.ResponseError(c, "invalid request body")
	}

	result, err := h.ChatRetention.PurgeChatStorage(c.UserContext(), req)
	if err != nil {
		return mapAuthError(c, err)
	}

	return c.JSON(utils.ResponseData{
		Status:  200,
		Code:    "SUCCESS",
		Message: "Chat storage purged",
		Results: result,
	})
}

func (h *Admin) CreateAccount(c *fiber.Ctx) error {
	var req domainAccount.CreateAccountRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.ResponseError(c, "invalid request body")
	}

	account, err := h.Auth.CreateAccount(c.UserContext(), req)
	if err != nil {
		return mapAuthError(c, err)
	}

	return c.JSON(utils.ResponseData{
		Status:  200,
		Code:    "SUCCESS",
		Message: "Account created",
		Results: account,
	})
}

func (h *Admin) ListAccounts(c *fiber.Ctx) error {
	accounts, err := h.Auth.ListAccounts(c.UserContext())
	if err != nil {
		return mapAuthError(c, err)
	}

	return c.JSON(utils.ResponseData{
		Status:  200,
		Code:    "SUCCESS",
		Message: "Accounts listed",
		Results: accounts,
	})
}

func (h *Admin) GetAccount(c *fiber.Ctx) error {
	account, err := h.Auth.GetAccount(c.UserContext(), c.Params("account_id"))
	if err != nil {
		return mapAuthError(c, err)
	}
	if account == nil {
		return c.Status(fiber.StatusNotFound).JSON(utils.ResponseData{
			Status:  fiber.StatusNotFound,
			Code:    "NOT_FOUND",
			Message: "account not found",
		})
	}

	return c.JSON(utils.ResponseData{
		Status:  200,
		Code:    "SUCCESS",
		Message: "Account retrieved",
		Results: account,
	})
}

func (h *Admin) UpdateAccount(c *fiber.Ctx) error {
	var req domainAccount.UpdateAccountRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.ResponseError(c, "invalid request body")
	}

	account, err := h.Auth.UpdateAccount(c.UserContext(), c.Params("account_id"), req)
	if err != nil {
		return mapAuthError(c, err)
	}

	return c.JSON(utils.ResponseData{
		Status:  200,
		Code:    "SUCCESS",
		Message: "Account updated",
		Results: account,
	})
}

func (h *Admin) CreateAccountKey(c *fiber.Ctx) error {
	var req struct {
		Name      string `json:"name"`
		ExpiresAt string `json:"expires_at"`
	}
	if err := c.BodyParser(&req); err != nil {
		return utils.ResponseError(c, "invalid request body")
	}

	var expiresAt *time.Time
	if req.ExpiresAt != "" {
		parsed, err := time.Parse(time.RFC3339, req.ExpiresAt)
		if err != nil {
			return utils.ResponseError(c, "invalid expires_at format, use RFC3339")
		}
		expiresAt = &parsed
	}

	result, err := h.Auth.CreateAccountKey(c.UserContext(), c.Params("account_id"), req.Name, expiresAt)
	if err != nil {
		return mapAuthError(c, err)
	}

	return c.JSON(utils.ResponseData{
		Status:  200,
		Code:    "SUCCESS",
		Message: "Account API key created",
		Results: map[string]any{
			"key": map[string]any{
				"id":         result.Key.ID,
				"key_type":   result.Key.KeyType,
				"key_prefix": result.Key.KeyPrefix,
				"name":       result.Key.Name,
				"account_id": result.Key.AccountID,
				"expires_at": result.Key.ExpiresAt,
				"created_at": result.Key.CreatedAt,
			},
			"api_key": result.PlainKey,
		},
	})
}

func (h *Admin) RevokeKey(c *fiber.Ctx) error {
	if err := h.Auth.RevokeKey(c.UserContext(), c.Params("key_id")); err != nil {
		return mapAuthError(c, err)
	}

	return c.JSON(utils.ResponseData{
		Status:  200,
		Code:    "SUCCESS",
		Message: "API key revoked",
	})
}

func mapAuthError(c *fiber.Ctx, err error) error {
	message := err.Error()
	switch message {
	case "authentication required", "invalid api key", "invalid api key format", "api key revoked", "api key expired", "global key required", "forbidden", "session keys cannot create other keys", "session keys cannot manage devices", "account is not active":
		status := fiber.StatusUnauthorized
		if message == "forbidden" || message == "session keys cannot create other keys" || message == "session keys cannot manage devices" {
			status = fiber.StatusForbidden
		}
		return c.Status(status).JSON(utils.ResponseData{
			Status:  status,
			Code:    "AUTHENTICATION_ERROR",
			Message: message,
		})
	default:
		return c.Status(fiber.StatusBadRequest).JSON(utils.ResponseData{
			Status:  fiber.StatusBadRequest,
			Code:    "BAD_REQUEST",
			Message: message,
		})
	}
}
