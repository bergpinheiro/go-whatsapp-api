# MEDIA

Generated: 2026-05-27

## OVERVIEW

Unified incoming media download, filesystem layout, presigned webhook URLs, and file purge when chat retention deletes messages.

## STRUCTURE

```text
media/
├── download.go    # DownloadFromMessage, TargetPath, organized under statics/media/
├── settings.go    # ShouldAutoDownload (global vs device override)
├── presigned.go   # SignDownloadURL, VerifyDownloadToken, BuildWebhookMediaPayload
└── purge.go       # PurgeLocalFiles, IsPathUnderMediaRoot
```

## PATH LAYOUT

`statics/media/{deviceID}/{chat}/{YYYY-MM-DD}/{messageID}.{ext}`

Files always on disk — not in SQL. DB stores path in `messages.local_media_path`.

## CONFIG (env)

| Variable | Role |
|----------|------|
| `MEDIA_AUTO_DOWNLOAD` | Global default |
| `MEDIA_SETTINGS_PER_DEVICE_ENABLED` | Use `device_settings.media_auto_download` |
| `MEDIA_RETENTION_FOLLOW_CHAT` | Delete files on message purge |
| `MEDIA_PRESIGNED_TTL` | Token lifetime |
| `MEDIA_PUBLIC_BASE_URL` | Base for webhook `download_url` |
| `WHATSAPP_WEBHOOK_SECRET` | HMAC signing key for tokens |

## REST

Public: `GET /media/s/:token` in `ui/rest/media.go` — no API key; validates token + path under `PathMedia`.

## CONVENTIONS

- `Download` skips re-download if `{messageID}.*` already exists in date dir.
- Webhook payload: `{ path, download_url, expires_at, mime_type, caption? }`.
- Purge only removes paths under `config.PathMedia`.

## ANTI-PATTERNS

- Do not use `utils.ExtractMedia` with random filenames for incoming messages.
- Do not expose raw `/statics/media/` in webhooks.
- Removed: `WHATSAPP_AUTO_DOWNLOAD_MEDIA`, `auto_download_media`.
