# DOMAINS

Generated: 2026-05-27

## OVERVIEW

Domain packages hold request/response DTOs and interfaces for usecases and storage. They are contracts, not execution layers.

## STRUCTURE

```text
domains/
├── account/       # Account CRUD DTOs
├── auth/          # API keys, auth context, IAuthUsecase / IAuthRepository
├── app/ chat/ device/ group/ message/ newsletter/ user/
├── device/        # DeviceSettings, PatchDeviceSettingsRequest, IDeviceSettingsUsecase
├── send/          # One file per send type + composed ISendUsecase
└── chatstorage/   # Entities, filters, IChatStorageRepository, IChatRetentionUsecase
```

## WHERE TO LOOK

| Task | Location | Notes |
|------|----------|-------|
| Auth contracts | `auth/interfaces.go`, `auth/context.go` | Key types: global, account, session. |
| Device settings | `device/settings.go`, `device/interfaces.go` | JSON fields mirror effective runtime config per device. |
| Chat retention admin | `chatstorage/retention.go` | `PurgeChatStorageRequest/Result`. |
| Add send request | `send/<type>.go`, `send/interfaces.go` | Keep `BaseRequest` embedding for chat targets. |
| Add storage method | `chatstorage/interfaces.go` | Update repository + `chatstorage_wrapper.go`. |

## DEVICE SETTINGS FIELDS (representative)

Merged from env defaults + DB patch: webhooks, presence, `media_auto_download`, `history_retention_days`, chatwoot block, auto-reply, mark-read, etc. Patch uses pointers; nil = unchanged.

## CONVENTIONS

- DTOs use JSON tags; preserve names used by REST, OpenAPI, and UI.
- Chat filters use `*bool` when unset differs from `false`.
- Storage entities carry `DeviceID`; messages also have `LocalMediaPath` for downloaded media.
- Some contracts expose whatsmeow types where already established (send/storage).

## ANTI-PATTERNS

- No validation, SQL, Fiber, or whatsmeow logic in domain packages.
- No unscoped chat/message repository methods.
- Do not reintroduce `auto_download_media`; use `media_auto_download`.
