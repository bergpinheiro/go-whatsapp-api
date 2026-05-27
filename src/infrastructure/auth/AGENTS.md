# PLATFORM AUTH

Generated: 2026-05-27

## OVERVIEW

Platform database stores accounts, API keys (global/account/session), device-to-account bindings, and JSON `device_settings`. Initialized via `cmd/platform_db.go` from `PLATFORM_DB_URI` (SQLite file or Postgres).

## STRUCTURE

```text
auth/
├── repository.go      # SQL CRUD, migrations inline, UpsertGlobalKeyFromEnv
├── device_settings.go # device_settings table access
├── bootstrap.go       # Bootstrap global key from APP_GLOBAL_API_KEY
├── hasher.go / keygen.go
└── dialect.go         # Postgres placeholder binding
```

## WHERE TO LOOK

| Task | Location | Notes |
|------|----------|-------|
| Repository contract | `../../domains/auth/interfaces.go` | |
| Usecase | `../../usecase/auth.go` | CreateAccount, keys, CanAccessDevice, requireGlobal. |
| REST | `../../ui/rest/admin.go`, `me.go` | Admin vs profile endpoints. |
| Middleware | `../../ui/rest/middleware/apikey.go`, `authz_device.go` | |

## KEY TYPES

- **global** — full admin; env bootstrap key.
- **account** — scoped to account's bound devices.
- **session** — single device; cannot manage other keys/devices.

## CONVENTIONS

- Keys stored hashed; plain key returned only on create.
- `UpsertGlobalKeyFromEnv` reactivates same prefix without revoke loop.
- Device settings JSON merges with env defaults in usecase layer.

## ANTI-PATTERNS

- Do not store plain API keys in DB.
- Do not skip auth middleware for new protected routes.
- Platform DB is separate from `DB_URI` (whatsmeow) and `CHAT_STORAGE_URI`.
