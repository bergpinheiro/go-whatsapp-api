# PROJECT KNOWLEDGE BASE

Generated: 2026-05-27
Commit: 79941c9
Branch: main

## OVERVIEW

Go WhatsApp Web Multi-Device is a Go 1.25.5 WhatsApp Web API server with REST and MCP SSE modes. It uses whatsmeow for multi-device sessions, Fiber for REST, plain Vue 3 modules for the embedded UI, API-key auth with accounts/device bindings, and **three configurable SQL backends** (SQLite file or Postgres) plus filesystem media.

## CHILD AGENTS MAP

Read the matching `AGENTS.md` **before** editing that area. Cursor skill: `.cursor/skills/gowa-codebase/SKILL.md`.

| Path | Scope |
|------|--------|
| [src/domains/AGENTS.md](src/domains/AGENTS.md) | DTOs, interfaces (`auth`, `device`, `chatstorage`, `send`, …) |
| [src/usecase/AGENTS.md](src/usecase/AGENTS.md) | Orchestration: auth, device settings, send, chat retention, … |
| [src/validations/AGENTS.md](src/validations/AGENTS.md) | ozzo-validation before usecases |
| [src/ui/AGENTS.md](src/ui/AGENTS.md) | REST/MCP/websocket adapters, middleware |
| [src/views/AGENTS.md](src/views/AGENTS.md) | Embedded Vue 3 UI (auth, devices, settings) |
| [src/infrastructure/whatsapp/AGENTS.md](src/infrastructure/whatsapp/AGENTS.md) | whatsmeow, events, webhooks, device manager |
| [src/infrastructure/chatstorage/AGENTS.md](src/infrastructure/chatstorage/AGENTS.md) | Chat mirror SQL, migrations, retention purge |
| [src/infrastructure/auth/AGENTS.md](src/infrastructure/auth/AGENTS.md) | Platform DB: accounts, API keys, device_settings |
| [src/infrastructure/media/AGENTS.md](src/infrastructure/media/AGENTS.md) | Media download paths, presigned URLs, file purge |
| [src/infrastructure/chatwoot/AGENTS.md](src/infrastructure/chatwoot/AGENTS.md) | Chatwoot sync and optional PG import |

Env reference: [src/.env.example](src/.env.example), Docker: [docker/.env.example](docker/.env.example).

## STRUCTURE

```text
go-whatsapp-web-multidevice/
├── src/                         # Go module root; run Go commands here
│   ├── main.go                  # go:embed views, then cmd.Execute
│   ├── cmd/                     # Cobra, rest/mcp, DB init (platform, chat, whatsapp)
│   ├── config/                  # Mutable package globals from flags/env
│   ├── domains/                 # Interfaces and DTOs; see child AGENTS
│   ├── usecase/                 # Business orchestration; see child AGENTS
│   ├── validations/             # ozzo-validation plus table tests
│   ├── ui/                      # REST, MCP, websocket adapters
│   ├── infrastructure/
│   │   ├── auth/                # Platform auth repository (SQLite/Postgres)
│   │   ├── media/               # Unified download, presigned URLs, purge
│   │   ├── whatsapp/            # Device manager, events, presence, webhooks
│   │   ├── chatstorage/         # Chat/message SQL + retention scheduler
│   │   └── chatwoot/            # Chatwoot REST sync and PG import
│   ├── views/                   # Embedded Vue 3 plain JS UI
│   ├── statics/                 # Runtime media, QR codes, send items
│   └── storages/                # Runtime SQLite DBs (when using file: URIs)
├── docs/                        # OpenAPI, webhook payload docs
├── docker/                      # Dockerfile, entrypoint, postgres/init.sql
└── docker-compose.yml           # Postgres + app (optional dev stack)
```

## STORAGE (three SQL backends + disk)

| Purpose | Env | Local default | Postgres |
|---------|-----|---------------|----------|
| Platform auth | `PLATFORM_DB_URI` | `file:storages/platform.db` | `postgres://…/gowa_platform` |
| WhatsApp session | `DB_URI` | `file:storages/whatsapp.db` | `postgres://…/gowa_whatsapp` |
| Chat history mirror | `CHAT_STORAGE_URI` | `file:storages/chatstorage.db` | `postgres://…/gowa_chatstorage` |
| Media files | — | `statics/media/` | always filesystem |

Init: `cmd/platform_db.go`, `cmd/chat_storage_db.go`, `infrastructure/whatsapp/database.go`.

## WHERE TO LOOK

| Task | Location | Notes |
|------|----------|-------|
| Add REST endpoint | `src/ui/rest/`, `src/usecase/`, `src/domains/` | Protected by `ApiKeyAuth` + `AuthzDevice` unless public. |
| Admin / global key | `src/ui/rest/admin.go`, `src/usecase/auth.go` | Requires global API key. |
| Device settings | `src/domains/device/`, `src/usecase/device_settings.go`, `src/infrastructure/auth/device_settings.go` | Merged with env defaults; PATCH partial updates. |
| Chat retention | `src/infrastructure/chatstorage/retention_scheduler.go`, `src/usecase/chat_retention.go`, `src/cmd/helpers.go` | Global + optional per-device `history_retention_days`. |
| Media download / webhook URL | `src/infrastructure/media/`, `src/infrastructure/whatsapp/event_message*.go` | `MEDIA_*` env; presigned `GET /media/s/{token}`. |
| Add chat storage method | `domains/chatstorage/interfaces.go`, `chatstorage/sqlite_repository.go`, `whatsapp/chatstorage_wrapper.go` | Append migrations only (currently **23**). |
| Add UI component | `src/views/components/`, `src/views/index.html` | Register imports; Platform section for auth/devices. |
| CLI / env | `src/cmd/root.go`, `src/config/settings.go`, `src/.env.example` | Global env = bootstrap defaults; many overridden by `device_settings`. |
| Docker dev | `docker-compose.yml`, `docker/.env.example` | Copy template to `src/.env`. |

## CODE MAP

| Symbol | Type | Location | Role |
|--------|------|----------|------|
| `initApp` | function | `src/cmd/root.go` | Wires platform DB, auth, chat storage, whatsmeow, usecases. |
| `initPlatformDB` | function | `src/cmd/platform_db.go` | SQLite or Postgres for platform auth. |
| `initChatStorageDB` | function | `src/cmd/chat_storage_db.go` | SQLite or Postgres for chat mirror. |
| `DeviceManager` | struct | `src/infrastructure/whatsapp/device_manager.go` | Active device registry. |
| `IAuthUsecase` | interface | `src/domains/auth/interfaces.go` | API keys, accounts, device access. |
| `IDeviceSettingsUsecase` | interface | `src/domains/device/` | Resolve/merge/patch per-device settings. |
| `IChatRetentionUsecase` | interface | `src/domains/chatstorage/retention.go` | Admin manual purge. |
| `SQLiteRepository` | struct | `src/infrastructure/chatstorage/sqlite_repository.go` | Chat SQL + dialect (SQLite/Postgres). |
| `deviceChatStorage` | wrapper | `src/infrastructure/whatsapp/chatstorage_wrapper.go` | Device-scoped storage for events. |
| `ApiKeyAuth` | middleware | `src/ui/rest/middleware/apikey.go` | `X-API-Key`; public paths include `/health`, `/media/s/*`, UI assets. |
| `DeviceMiddleware` | middleware | `src/ui/rest/middleware/device.go` | Resolves `X-Device-Id`. |

## CONVENTIONS

- Go commands run from `src/`; repo root is not the Go module root.
- Config: Cobra flags → env/Viper → `src/.env`.
- REST and MCP share `initApp` but must not run together in one process on the same whatsmeow state.
- `deviceSettingsUsecase` is initialized **before** `sendUsecase` in `initApp`.
- Device-scoped REST: `whatsapp.ContextWithDevice(c.UserContext(), getDeviceFromCtx(c))`.
- Chat/message `device_id` in DB = `client.Store.ID.ToNonAD().String()` after login.
- Optional booleans in filters/settings use `*bool` (nil = not provided).
- Commit titles/descriptions in **English**.

## ANTI-PATTERNS

- Do not query chats/messages without `device_id` scoping in user-facing flows.
- Do not use raw `@lid` JIDs for DB lookups; use `NormalizeJIDFromLID()`.
- Do not add `IChatStorageRepository` methods without updating wrapper + repository.
- Do not insert migrations in the middle of `getMigrations()`; append only.
- Do not use removed env vars: `WHATSAPP_AUTO_DOWNLOAD_MEDIA`, `WHATSAPP_CHAT_STORAGE`, `auto_download_media` (use `MEDIA_*` / `media_auto_download`).
- Do not expose `/statics/media/` as the webhook download URL; use presigned `/media/s/{token}`.
- Do not commit `src/.env`, `statics/`, `storages/*.db`, or build artifacts.

## COMMANDS

```bash
cd src && go run . rest
cd src && go run . mcp
cd src && go build -o whatsapp
cd src && go test ./...
docker compose up --build
```

Copy env: `cp src/.env.example src/.env` (or `docker/.env.example` for Compose).
