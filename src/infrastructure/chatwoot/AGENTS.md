# CHATWOOT INFRASTRUCTURE

Generated: 2026-05-27

## OVERVIEW

Chatwoot REST client, live/history sync, optional direct Postgres import. Settings can be global (`CHATWOOT_*` env) or per-device via `device_settings.chatwoot`.

## STRUCTURE

```text
chatwoot/
├── client.go       # Chatwoot REST API
├── sync.go         # Sync service, media download for import
├── sync_types.go
├── types.go
└── pgimport/       # Direct PG writer (optional history import)
```

## WHERE TO LOOK

| Task | Location | Notes |
|------|----------|-------|
| REST handlers | `../../ui/rest/chatwoot.go` | Sync + webhook (public POST). |
| Config resolution | `device_settings` + env | Per-device overrides when patched. |
| Media for sync | `sync.go` `downloadMedia` | Temp files; separate from `infrastructure/media` paths. |

## CONVENTIONS

- Webhook routes registered on root app **before** `ApiKeyAuth` (public).
- Outbound sync needs device context and logged-in client.
- `ChatwootImportDBURI` enables direct PG import path (distinct from live API).

## ANTI-PATTERNS

- Do not log API tokens.
- Do not assume all historical media downloads succeed.
- Do not conflate Chatwoot temp download paths with `local_media_path` / presigned webhook URLs.
