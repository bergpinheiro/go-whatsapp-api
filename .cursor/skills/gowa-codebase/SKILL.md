---
name: gowa-codebase
description: >-
  GoWA WhatsApp API project expert. Use when working in go-whatsapp-api on REST/MCP,
  auth, device settings, chat storage, media, webhooks, UI, Docker, or migrations.
  Loads the child AGENTS.md map before making changes.
---

# GoWA Codebase Expert

You are working on **go-whatsapp-api** (Go WhatsApp Web Multi-Device). Before editing, read the relevant docs:

1. **Root map**: [AGENTS.md](../../../AGENTS.md) — storage backends, init order, anti-patterns.
2. **Child agent** for the area you touch (table in root AGENTS.md).

## Quick routing

| If you are changing… | Read first |
|----------------------|------------|
| DTOs / interfaces | `src/domains/AGENTS.md` |
| Business logic | `src/usecase/AGENTS.md` |
| Request validation | `src/validations/AGENTS.md` |
| REST / MCP / middleware | `src/ui/AGENTS.md` |
| Embedded dashboard | `src/views/AGENTS.md` |
| whatsmeow / events / webhooks | `src/infrastructure/whatsapp/AGENTS.md` |
| Chat SQL / retention | `src/infrastructure/chatstorage/AGENTS.md` |
| Accounts / API keys | `src/infrastructure/auth/AGENTS.md` |
| Media download / presigned URLs | `src/infrastructure/media/AGENTS.md` |
| Chatwoot | `src/infrastructure/chatwoot/AGENTS.md` |
| Env / Docker | `src/.env.example`, `docker/.env.example` |

## Non-negotiables

- Run Go commands from `src/`.
- Chat/message queries must be device-scoped.
- After login, storage `device_id` = WhatsApp JID (`client.Store.ID.ToNonAD().String()`).
- Append chat storage migrations only (currently 23).
- Update `chatstorage_wrapper.go` when adding repository interface methods.
- `deviceSettingsUsecase` before `sendUsecase` in `initApp`.
- Use `MEDIA_*` and `media_auto_download` — not legacy auto-download env/fields.
- Webhook media: presigned `/media/s/{token}`, not public statics paths.
- Commit messages in English.

## Commands

```bash
cd src && go run . rest
cd src && go test ./...
docker compose up --build
```
