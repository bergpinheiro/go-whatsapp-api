# UI ADAPTERS

Generated: 2026-05-27

## OVERVIEW

`ui/` adapts HTTP REST, MCP SSE tools, and websockets to domain usecases. Parse transport payloads and delegate; no WhatsApp business logic.

## STRUCTURE

```text
ui/
├── rest/
│   ├── admin.go           # Accounts, keys, chat-storage purge (global key)
│   ├── media.go           # GET /media/s/:token (public presigned download)
│   ├── device_settings.go
│   ├── me.go              # Auth profile, session keys
│   ├── middleware/
│   │   ├── apikey.go      # X-API-Key; public path allowlist
│   │   ├── authz_device.go
│   │   └── device.go      # X-Device-Id resolution
│   └── …                  # Domain handlers (send, chat, message, …)
├── mcp/                   # MCP tools; default-device context
└── websocket/             # Device status hub
```

## WHERE TO LOOK

| Task | Location | Notes |
|------|----------|-------|
| Add REST route | `rest/<domain>.go`, register in `cmd/rest.go` | Most routes behind `ApiKeyAuth` + `AuthzDevice`. |
| Public routes | `cmd/rest.go`, `middleware/apikey.go` | `/health`, `/media/s/*`, UI assets, chatwoot webhook. |
| Admin | `rest/admin.go` | Global API key via `authUsecase.requireGlobal`. |
| Device settings REST | `rest/device_settings.go` | Device-scoped GET/PATCH. |
| MCP tool | `mcp/<domain>.go` | `ContextWithDefaultDevice`. |

## CONVENTIONS

- Success: `utils.ResponseData{Status: 200, Code: "SUCCESS", Message, Results}`.
- Device-scoped handlers: `whatsapp.ContextWithDevice(c.UserContext(), getDeviceFromCtx(c))`.
- Device management routes: no `DeviceMiddleware`; operational routes use header device group.
- Auth header: `X-API-Key`; device header: `X-Device-Id`.
- MCP coverage < REST; add tools only when useful for agents.

## ANTI-PATTERNS

- Do not put whatsmeow/storage logic in handlers.
- Do not register device-scoped routes outside `DeviceMiddleware` without explicit reason.
- Do not add public routes without updating `isPublicPath` in `apikey.go`.
- MCP: do not assume `X-Device-Id` header exists.
