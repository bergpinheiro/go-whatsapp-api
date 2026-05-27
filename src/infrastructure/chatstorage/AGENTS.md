# CHAT STORAGE

Generated: 2026-05-27

## OVERVIEW

`SQLiteRepository` (name retained) implements chat/message storage for **SQLite or Postgres** via `dialectDB` and `bindQuery`. Contract: `domains/chatstorage.IChatStorageRepository`.

## WHERE TO LOOK

| Task | Location | Notes |
|------|----------|-------|
| DB init | `../../cmd/chat_storage_db.go` | `CHAT_STORAGE_URI`: `file:` or `postgres:`. |
| Dialect | `dialect.go`, `dialect_db.go` | `?` → `$1` for Postgres; `dialectTx.Query` for tx reads. |
| Repository | `sqlite_repository.go` | Migrations, CRUD, purge, `local_media_path`. |
| Retention job | `retention_scheduler.go` | Started from `cmd/helpers.go` when `CHAT_STORAGE_RETENTION_DAYS > 0`. |
| Wrapper | `../whatsapp/chatstorage_wrapper.go` | Device-scoped access from events. |

## MIGRATIONS

Append-only in `getMigrations()` — **23 migrations** (latest: `local_media_path` on `messages`).

## RETENTION

- `PurgeMessagesOlderThan(deviceID, cutoff)` — empty deviceID = all devices.
- When `MEDIA_RETENTION_FOLLOW_CHAT=true`, collects `local_media_path` before delete and calls `media.PurgeLocalFiles`.
- Per-device days: `CHAT_STORAGE_RETENTION_PER_DEVICE_ENABLED` + `device_settings.history_retention_days`.

## CONVENTIONS

- PK: `chats (jid, device_id)`, `messages (id, chat_jid, device_id)`.
- `GetMessages` / `SearchMessages` require device ID.
- `messageSelectColumns` constant — keep SELECT lists in sync with `scanMessage`.
- `UpdateMessageLocalMediaPath` after media download.
- `status@broadcast` display name → `Status`.

## ANTI-PATTERNS

- Do not reorder old migrations; append only.
- Do not add repository methods without wrapper implementation.
- Do not assume SQLite-only SQL in new queries; use `r.q()` / dialect binding.
