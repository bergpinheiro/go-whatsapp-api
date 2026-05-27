# USECASE

Generated: 2026-05-27

## OVERVIEW

Usecases orchestrate validation, auth/device lookup, WhatsApp operations, storage, and response mapping.

## WHERE TO LOOK

| Task | Location | Notes |
|------|----------|-------|
| Auth / API keys | `auth.go` | Global key required for admin; session keys scoped to device. |
| Device settings | `device_settings.go` | `ResolveSettings`, merge env defaults, validate patches. |
| Chat retention admin | `chat_retention.go` | `PurgeChatStorage`; global key only. |
| Send message/media | `send.go`, `send_prepare.go` | Uses resolved device settings (composing, mark-read). |
| Chat listing/history | `chat.go` | Device ID from context → repository filters. |
| Message download | `message.go` | Uses `infrastructure/media`; persists `local_media_path`. |
| Device operations | `device.go` | `DeviceManager` + auth bindings. |

## CONVENTIONS

- Constructors: `New*Service` returning domain interface.
- Validate first: `validations.Validate*`.
- Client: `whatsapp.ClientFromContext(ctx)`.
- Auth checks: `domainAuth.MustFromContext(ctx)` for key type / account scope.
- Device settings: always `ResolveSettings` before send/presence/webhook behavior that depends on config.
- Errors: `pkg/error` aliases, validation wraps, contextual `fmt.Errorf`.

## INIT ORDER (cmd/root.go)

`deviceSettingsUsecase` must exist before `sendUsecase` and `chatRetentionUsecase`.

## ANTI-PATTERNS

- Do not fall back to global client when device context is set.
- Do not skip validation because REST parsed the body.
- Do not return Fiber/MCP types from usecases.
- Do not read chat/message data without device scope.
