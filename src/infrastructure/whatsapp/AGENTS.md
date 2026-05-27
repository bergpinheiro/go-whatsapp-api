# WHATSAPP INFRASTRUCTURE

Generated: 2026-05-27

## OVERVIEW

whatsmeow clients, multi-device lifecycle, events, webhooks, presence, device settings provider, and event-side chat storage wrapper.

## WHERE TO LOOK

| Task | Location | Notes |
|------|----------|-------|
| Device lifecycle | `device_manager.go`, `device_instance.go`, `client_lifecycle.go` | Registry, load, purge, reconnect. |
| Event routing | `event_handler.go`, `event_*.go` | Central switch for whatsmeow events. |
| Incoming messages | `event_message_handler.go`, `event_message_handler_media.go` | Store message → auto-download → webhook. |
| Webhook payloads | `event_message.go`, `webhook_forward.go` | Media uses presigned URLs via `buildWebhookMediaPayload`. |
| Device settings runtime | `device_settings_provider.go` | `resolveRuntimeDeviceSettings(ctx, deviceID)`. |
| Presence | `presence_pulse.go`, `presence_coordinator.go`, `event_chat_presence.go` | Activity + optional pulse scheduler. |
| JID / context | `jid_utils.go`, `context_device.go` | LID normalization, `ContextWithDevice`. |
| Storage wrapper | `chatstorage_wrapper.go` | All `IChatStorageRepository` methods including retention + `UpdateMessageLocalMediaPath`. |
| Session DB | `database.go` | `DB_URI`: `file:` (sqlite) or `postgres:`. |

## MEDIA FLOW

1. `handleAutoDownloadMedia` — all media types, uses `infrastructure/media.DownloadFromMessage`.
2. Persists `local_media_path` via `UpdateMessageLocalMediaPath` (storage device ID from `client.Store.ID`).
3. Webhook `buildMediaFields` reuses download (skip if file exists); payload includes `download_url` + `expires_at`.

Settings: `media.ShouldAutoDownload(settings.MediaAutoDownload)` respects `MEDIA_SETTINGS_PER_DEVICE_ENABLED`.

## CONVENTIONS

- DB `device_id` = `client.Store.ID.ToNonAD().String()` after login.
- Event handlers: `ContextWithDevice(ctx, instance)` before downstream logic.
- Webhooks: goroutine + timeout; log errors without blocking event loop.
- Receipt filter: keep `evt.Sender.Device != 0` check.

## ANTI-PATTERNS

- Do not use `instance.ID()` as chat/message `device_id` after WhatsApp JID exists.
- Do not download to `storages/` for media; use `statics/media/` via `infrastructure/media`.
- Do not put raw filesystem paths in webhooks without presigned URL.
- Do not bypass wrapper for event-side storage.
